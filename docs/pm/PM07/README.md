# PM07 — Controller Deployment & Push Planning

## 当前任务 · 所选节点配置与快速部署

管理员从节点行进入内核配置，编辑默认设置，保存后核对将发往该节点的 Core JSON，显式应用并读回原任务与运行修订。PM07-2343 负责两个现售内核的这条路径及既有高级能力。首段选择一个真正可用的目标，PM 独验与合并。[管理任务 #2343](https://github.com/wcyws/xui/issues/2343) · [首段合同与参考来源](workers/quick-deploy-2346.md) · [领域跟踪 #7](https://github.com/wcyws/xui/issues/7)

sing-box 空草稿现可从所选节点读取已装版本，编辑默认入站并在同一节点核对、应用及回访。PM 在 xnode-1 用 1.14.6/.24 比对页面和实际上传 JSON，在新中心候选上核原 Task 返回原筛选清单。[管理员步骤与两次实机验收](workers/quick-deploy-sing-box-2351.md#pm-独立实机验收) · [产品 PR #2353](https://github.com/wcyws/xui/pull/2353)

## sing-box 首条真实节点应用 #2271

PM07-sing-box-2271 直属 SUPERVISOR，在唯一产品分支 `codex/pm07-sing-box-2271` 集成。用户从固定安装包进入中文中心，为独立节点接入、初始化，保存并显式应用普通 sing-box 入站，回读同一节点的运行版本和修订，并亲自发起代理验证。[正式任务](https://github.com/wcyws/xui/issues/2271#issuecomment-7122125665) · [本期合同及覆盖](workers/sing-box-2271.md) · [领域跟踪 #7](https://github.com/wcyws/xui/issues/7)

双稳定版应用沿 [#2273](https://github.com/wcyws/xui/pull/2273) 集成。普通 sing-box 正式下发需要能执行本地持久计量的节点管理组件。应用时保留官方内核，按原稳定身份计量，现有中心账本接续断采。 [管理员流程及验证](workers/sing-box-2271.md#稳定版正式下发和持久计量)

固定 [中心 .36](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.36) 已从空库独验正常简中节点行 → 同 ID 详情 → 同行内核配置。两条登记分别保存 Xray 26.7.28、sing-box 1.14.5 草稿，A→B→A 均重读正确 ID 和目标。生产配置页略过未接 provider 的两个旧可选快照读取。实际草稿、已存观察及其错误沿原来源，两条验收登记均无节点采集。 [逐节点操作和各版实测](https://github.com/wcyws/xui/issues/2271#issuecomment-7237862973) · [选择与观察合同](workers/sing-box-2271.md#同一节点行进入内核配置)

固定 [中心 .35](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.35) 已在原 #2309 的在役 Debian 12 amd64 节点独验 `.18/1.14.4 → .23`。原 Node、DB、配置和官版 1.14.4 保持，Agent 实际更新到 .23。在同节点从简中中心保存额度 A 和已绑定客户端的 B 后，节点分别持久保存 A 策略及客户端资格，执行均止于计量。相同源前态可按用途择一：取得上述两项接收能力选 .23，.19 保有原 1.14.6 运行观察用途。 [管理员步骤及证明](workers/sing-box-2271.md#已纳管-1144-节点直接更新管理组件-2311)

固定 [中心 .33](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.33) 已从 .21 正常更新至 [管理 .22](https://github.com/wcyws/xui/releases/tag/management-v0.1.7-pm07.22)，并在同一官版 1.14.6 节点亲验已保存入站、全局身份、启用 Binding 和显式额度 B。中心自动重读精确值，同一节点持久保存 F12 资格，执行停在计量阶段。运行 Core 保持同一代，业务修订尚未产生。[用户步骤及实机结果](workers/sing-box-2271.md#已绑定客户端的全局额度-b)

固定 [中心 .34](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.34) 从该 .33/.22 配对重开同一已存草稿及启用绑定，编译和 1.14.6 草稿官校通过。正式下发在中心创建修订和任务之前拒绝，中文页面保留原回包及请求 ID，并提供返回同一节点再次校验的入口。[同一已存绑定的下发结果](workers/sing-box-2271.md#同一已存绑定的下发结果)

固定 [中心 .32](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.32) 已在既有 .20／官方 sing-box 1.14.6 节点从简中中心显式更新至 [管理 .21](https://github.com/wcyws/xui/releases/tag/management-v0.1.7-pm07.21)。在同一节点行保存额度 A 和计量方式后，中心精确读回，Node 持久保存同次策略并返回计量阶段执行不可用。正式可恢复计量、施限与同修订应用仍待证明。 [用户步骤及实机结果](workers/sing-box-2271.md#已管-1146-节点的线上额度接收)

固定 [中心 .31](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.31) 与 [公开引导组件 .20](https://github.com/wcyws/xui/releases/tag/bootstrap-v0.1.7-pm07.20) 已在 Debian 12 amd64 冷节点从空库简中中心实测。管理员创建凭据和节点、测试 SSH，显式选择官方 1.14.6 与匹配组件后开始初始化，从原任务及「任务记录」读回成功，打开同一节点详情读到实际版本、实例 0 / 0 B 和节点时间。旧 1.14.4/.13、1.14.5/.16、管理组件更新和历史冻结重试依原资格。两现场已归还；正式部署候选和业务应用取原合同。 [固定包步骤与现场](workers/sing-box-2271.md#固定-31-的-sing-box-1146-冷初始化)

固定 [中心 .30](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.30) 与 [管理组件 .19](https://github.com/wcyws/xui/releases/tag/management-v0.1.7-pm07.19) 已在同一 Debian 12 amd64 受管节点实测。管理员在简中「内核配置 → 内核版本」选择 `.18 → .19`，确认后从原任务读到实际组件升级成功，原 1.14.4 Core 同代运行。同一节点实际启动官方 1.14.6 后，正常「节点 → 详情」读到版本、实例 0 / 0 B 和节点 UTC；恢复原 .18 与新代 1.14.4 后再次读回。启动及恢复由现场原 binder/systemd 触发，业务应用修订为空。仍须完成正式应用、实际施限和同修订代理。[固定包操作与实证](workers/sing-box-2271.md#同节点的-sing-box-1146-管理观察与组件更新)

固定 [中心 .29](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.29) 可在正常简中「内核配置 → 内核版本」把 `1.14.6` 加入本地草稿并明确保存。重开同一节点后，编译和校验消费已保存目标。无 TLS 时用中心 1.14.6 musl，有 TLS 时用所选节点已装的同版 native。PM 在原管理组件 .18 的 Debian 12 amd64 节点独验两条校验路径，节点仍运行同一代 1.14.4，业务应用修订为空。原 1.14.4 和 1.14.5 草稿与校验照常。 [操作与独验](workers/sing-box-2271.md#固定-29-的-sing-box-1146-保存与官校)

在役用户从保同目录 data/key 的简中中心进入「内核配置 → 内核版本」，选择与节点实际前态对应的固定管理配对，显式更新该 Node 的可信 CLI 和 Agent。随后选择 1.14.6，从独立安装 Task 核官方文件并回读当前仍在运行的 Core。原 [#2308](workers/sing-box-managed-install-5734.md) 支持 `.16/1.14.5` 到专用 `.17`，完整现场仍缺同配对 Node 侧实址或恢复件，其 `.26` 原闭库/key 留存。固定 [中心 .28](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.28) 与 [管理专用 .18](https://github.com/wcyws/xui/releases/tag/management-v0.1.7-pm07.18) 已在另一套 `.7/1.14.4` 的真实既有节点验证两次用户操作。新 Agent 确实加载，官版 1.14.6 文件已核，同一 1.14.4 进程持续运行且中心新读数相符。两处现场已归还。 [#2309](workers/sing-box-existing-node-5752.md#固定发行与实机结果)

固定 [中心 .26](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.26) 与 [公开 Node .16](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.16) 已从空库正常简中中心独立亲验 Debian 12 amd64 冷节点。沿添加凭据、节点和 SSH 测试，显式选择官方 1.14.5 与匹配组件，经初始化 Task 完成系统安装并在同一节点详情读回实际版本、同代实例 0 B / 0 B 和节点采样时间。两机已归还。1.14.4／Node .13 及历史明确失败原计划重试继续支持。 [#2307 固定资产与实机](workers/sing-box-cold-bootstrap-2307.md#pm-独立验收与接续)

固定 [中心 .25](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.25) 与 [Node .15](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.15) 已在同一 Debian 12 amd64 节点亲验官方 1.14.4 → 1.14.5 → 1.14.4 管理运行。沿原服务绑定、systemd、Agent、中心 SSH 轮询及 SQLite，「节点 → 详情」显示三次实际版本、同代实例收发和节点采样 UTC。现场仅回环管理、无业务入站，由现场触发现有绑定/重启，恢复原试用并归还两节点。正式 Push、可恢复 A/B、实际施限、业务修订及同修订代理沿 [#2271](https://github.com/wcyws/xui/issues/2271) 接续。 [#2306 合同和实证](workers/sing-box-managed-runtime-2306.md#独立现场与接续)

[Node v0.1.7-pm07.14](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.14) 已独立验收 [#2305 部署候选](workers/sing-box-node-candidate-2305.md#独立实机与固定发行)。在实际运行 1.14.4 的 Debian 12 amd64 节点，同一次已保存和编译的 1.14.5 经原持久 Revision 与匹配策略 Bundle 到原 CLI/Agent，用可信已装 1.14.5 官件核实际资格筛选的候选，退出 0 并回报目标、官件和配置摘要。原 1.14.4 对照也走各自官件。缺目标程序及目标 TLS 文件分别在实际阶段拒绝。随后当前计量不可用，实际运行仍为同代 1.14.4、业务运行修订为空，现场已归还。正常显式 Push、可恢复 A/B、实际施限、运行修订和同修订代理仍沿原任务。 [实机证据](https://github.com/wcyws/xui/issues/2271#issuecomment-7222771350)

固定 [中心 .24](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.24) 完成 [#2304 同节点 sing-box 目标保存与官校](workers/sing-box-2271.md#固定-24-的同节点-sing-box-目标保存与官校-2304)。在「内核配置 → 内核版本」选择 1.14.5，将目标加入本地草稿后显式保存。重新打开同一节点，按已保存目标编译与校验。1.14.4 草稿继续可保存、编译和校验。无 TLS 由中心同版官方程序校验，有 TLS 由所选节点同版官方程序校验证书及私钥引用。PM 在 Debian 12 amd64 的实际 Docker .24／公开 Node .13 独验两条路径，页面与独立 SSH 均读到同一代 1.14.4 仍在运行，业务修订为空，两端归还。正式业务 Push、实际运行升级及同修订代理继续沿 [#2271](https://github.com/wcyws/xui/issues/2271)。

固定 [中心 .23](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.23) 与[公开 Node .13](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.13) 的空库纳管、显式安装 1.14.5、文件核验及同代 1.14.4 运行实证按原版保留。此前 .22／.12 的官方 1.14.3 和 .21／.7 的初始化、日志和双存储证据仍取对应版本。 [实测与操作](workers/sing-box-2271.md#固定-23-与公开-node-13-的官方-sing-box-1145-安装)

[节点列表中心额度](workers/sing-box-2271.md#中文节点列表直接读取中心-a-额度-5661) 从中心策略读取同节点精确字节、真实 0 或未取得。保存后同一行自动重读，编辑器分别显示中心保存、节点接收和施限。固定 .21 沿用前轮同屏保存及重读实测的中心程序。在 Debian 12 amd64 的 Docker 29.6.2 默认 containerd 镜像存储和经典 `overlay2`，两边均从同一 GitHub 资产执行同一安装命令，浏览器打开中文节点页并进入任务页。停止后重跑及 Docker 重启均复用原容器、数据库和密钥。错配同名对象被拒绝并保全已存在文件。 [固定 .21 安装命令](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.21) · [双存储实测](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.21/docker-store-verification.json) · [额度保存实测](https://github.com/wcyws/xui/issues/2271#issuecomment-7217116526)

固定 [controller-2273-dual-core.19](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.19) 的 [#2302](workers/sing-box-2271.md#已存监测入口离开草稿后的显式停止-2302) 已独验：原设置代理检查对已离开当前草稿的持久选择提供明确勾选项，管理员显式取消后经原 Save 完整 PUT，保其余选择和原观察。固定 .18 新库正常两选择、删除一入站后原窗口无取消/Save400 是实际反证；新固定包另一新库两独立身份与 Binding，未取消原400、取消编辑零PUT、停止一项 PUT200 且另一整 record/version/next_due/attempt/result 同值，同库新进程重开相同，最后一项显式[]/200/再重开为空，零修订和任务。产品 `c0d66f55b767c7845df1ca9b55d52afde3a9e296`，安装资产 794244179 / 78,762,251 B / SHA256 `3bc4585e7027ddbbd230597cf106961f78e0363a536e6074c80f1917bdefc746`，6 资产官源实际下载逐字相同。仅共享监测管理界面，原后端校验、选择频率/历史、官方 Core/Node、.18/现有试用与正式 latest 保持；合成离线 Node 原结果 unavailable，不是现场/正式应用/真实代理。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.19/probe-selection-verification.json)。

固定 .19 的 [已保存 YAML 原节点恢复（5622）](workers/sing-box-2271.md#saved-yaml-roundtrip-5622) 已独验普通 sing-box VLESS RAW/None：中文界面下载完整已存草稿、编辑端口并 Save、明确用原文件恢复；同一节点版本 2→3→4、初始/恢复的完整 Document 和已有身份/Binding 保持，新进程与浏览器重开、三次正常编译 HTTP200、最终 native 原端口和原成员与初始相同。原文件与同版本 HTTP 下载逐字相同；导入响应观察受限，实际持久化/独立 GET 证明成功，不重放。无产品或发行变更、无实际 Push/施限或同修订代理声明；使用步骤见原任务。

直属 [5628 区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7183789425) 的[真实首差及合同](workers/sing-box-2271.md#dual-singbox-install-5628) 已核官方 1.14.3 两 native 官件：固定 .19 的安装 API 原 400、零 Task，仅登记官件仍在固定 .4 Node installer 失败。随后 [#2303](workers/sing-box-2271.md#dual-singbox-install-5632) 只在同一清单、按所选版可信安装/独立文件读取及用途隔离接通 .3。Worker 62db8e7a 的独立隔离节点先三条真实 Task、同节点两文件；[5640 直属区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7184862926) PM 再用事前封存的不同 Node/DB/key、原 PM 私有 Debian12 amd64 根和独立同源三程序，实际嵌入简中版本面板取消零 POST、三次确认各一次真正安装 POST，经认证 SSH/node native HTTPS 自下载/Agent；.4 新装、.3 新装、.3 同版复用均 succeeded/complete，四次独立正常文件读取零额外 Task，最终同节点两官方路径 verified，实际 SHA/version/inode/mtime 亲验一致。原 .4 管理进程/Agent/有效配置、saved .4 Draft、9中心业务表和6 Node表保持；.3 仅安装/文件核验，.4 草稿/运行资格、引导/校验器与 Xray 中心客户端不变。本片已将 Worker 产品内容原样集成唯一 draft #2273（产品 5ef7f89044170ea6f4ebf103317f1b25b38a721f），未合并或发布整 PR，固定 .19 与旧 Node 配对及原试用保持；arm64 只有官件文件/ELF 证明，非现场 systemd、正式运行升级或完整代理应用。原 A/B/实际施限、创建修订前 Push503 与 [来源待答](https://github.com/wcyws/xui/issues/1403#issuecomment-7183310814) 保持；[独立亲验与证据](workers/sing-box-2271.md#dual-singbox-install-5640)。

直属 [5594 区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7179798131) 的 [#2301](workers/sing-box-2271.md#普通-direct-解析族与单族源-ip-同修订候选-2301) 已独验固定 [Node v0.1.7-pm07.10](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.10)（产品 3e8c8ae5e0b5b06caa093884510166564d63c360）。只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 PM 派前真实 11 同次保存/持久 revision/B→matched Bundle，.9 的默认和仅 v4/v6 三次 check0/独立摘要、6 次成功1资格拒绝，四策略及四组合8次 prepare；.10 用同一独立11 Bundle及 A 父拒绝共12 check0/摘要同、旧3摘要完全同，实际同摘要18次普通 TCP 请求16成功2资格拒绝、A父拒绝无业务监听；原6表/管理代、accounting/正式Push503保持。 实际6官方发行件逐字核同，arm64仅构建；原中心 .18/默认Node .7/显式 .8/.9 与原试用保持。正式应用、真实施限/可恢复A/B、运行修订和同修订中心代理未交。

直属 [5586 区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7178680810) 的 [#2300](workers/sing-box-2271.md#普通-vless-传输tls-同修订资格与-node-正常候选官校-2300) 已独验固定 [Node v0.1.7-pm07.9](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.9)（产品 60f655f5956aa91d69024bc2bc6ab106e4fdb426）。.18 原普通 VLESS RAW/WS/gRPC 的 None/TLS 七形态（含空服务名）同真实持久编译、原 matched Bundle 与实际最近 A/B/expiry 在原 Node CLI/Agent 独占入口过滤；保稳定 name/UUID、原 path/service_name 与目标绝对证书/私钥引用，不变更客户端已有无损导出及信任，A 父拒绝移除业务入站。PM 以不同独立合成输入 .8 原六 prepare 反证、拟发行 amd64 .9 同源8 check0/独立摘要和缺key check1、原14次正对照与候选17次7允许10拒绝（含信任负控、父拒绝无监听）亲验。6官方发行件逐字核同，arm64仅构建。原 [#2299/Node .8](https://github.com/wcyws/xui/releases/tag/v0.1.7-pm07.8) 的普通 HY2/TLS 和原 .18、默认 Node .7、原试用保持，18W均accepted；原计量未解决则 check0 仍 accounting failed/unknown、apply skipped、无运行修订/Complete/实际施限；正式 Push503、可恢复A/B及同中心同修订代理未完成。

当前 Alpine 固定管理候选提供 Xray 26.11.9／.3，以及 sing-box 1.14.4／.13、1.14.5／.16、1.14.6／引导专用 .20。显式安装和文件核验另沿原版本目录。sing-box 空 Debian 12 amd64 节点从中文中心完成管理初始化，节点列表和详情读取同一官方实例的上传、下载及节点采样 UTC。普通无 TLS VLESS RAW/WS/gRPC 保存、官方校验及可无损表示的所选身份静态下载已独验；.9 新增普通 RAW TLS 现有节点路径引用的保存、重开与原生编译；.10 已接通所选可信 SSH 目标上固定官方程序对同次已保存草稿原生字节的独立只读校验，正常中文通过/官方拒绝/不可用已独验；.11 已独验该普通 RAW TLS 同次所选身份的三格式实际下载、手填/主机名绑定与固定客户端真实信任和本地访问。原 .17 普通 gRPC+TLS 保持；.18 普通 Hysteria2/TLS 的原 HY2Auth、Node 证书及固定客户端也已独验。正式 Push 仍为 503。5415 核六份同版 Linux 官方程序、构建及成熟参考：未找到按入站、出站、稳定用户分别累计且断采后可恢复的正式来源，实例汇总不能代替 A/B，权限/计量合同不变。直属据来源或用户取舍决定后继；持久 A/B、真实施限、业务 Apply、同修订读回与中心代理仍由原能力接续。 [当前固定管理候选 .31](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.31) · [原 .18 HY2 固定包](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.18) · [上一固定 .17](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.17) · [计量依赖](workers/sing-box-2271.md#固定官方发行的计量依赖-5415) · [独立验收与覆盖](workers/sing-box-2271.md)

直属 [5572](https://github.com/wcyws/xui/issues/2271#issuecomment-7175767455) 的 [#2298](workers/sing-box-2271.md#普通-hysteria2-与-tls-2298) 已独验固定 [controller-2273-dual-core.18](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.18)。普通单 Hysteria2/TLS 与 direct 正常中文选择/编辑、显式 Save/同库新进程重开；同源 enabled Binding、原 HY2Auth 与稳定统计名投影 native type=hysteria2/users.name/password，保原普通默认60秒（native udp_timeout=60s）及目标 Node 一对绝对证书/私钥引用。沿原所选目标固定 1.14.4 官校，原 saved_draft 同选定成员三格式：原 raw/Base64 官方 HY2 URI insecure=0、正常 CA/SNI 与可选 leaf pin 叠加；Xray JSON 同次 auth/version2/network=hysteria、原独立叶 pin 或正常 CA/name。私有 CA 另明确配置，不自动补信任或复制私钥。 PM 从固定 .17 正常表单无 HY2、literal Save/GET200 Compile400 的真实反证开始，以独立两合成认证目标、两已保存身份/三 Binding、同 DB/key 新进程重开、实际两目标官校正反、12 项下载与固定官方两客户端 9 次实际本地 UDP/QUIC 代理请求（3 成功、6 预期拒绝、失败零命中）独验。原 Xray、VLESS 三传输及原 direct、A/B/施限、正式 Push503、应用修订和同修订中心代理不变；非现场应用或公共信任。 产品 e735f926be193d033a322e9ef4fb434338be31ec，安装资产 793471000 / 80,543,681 B / SHA256 dda1b47493519e6791174690f7f1eeb9acae905c3146798853fabc9629602365，6 发行资产官方 HTTPS 全部实际字节读回相同。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.18/hy2-verification.json)。

直属 [5564](https://github.com/wcyws/xui/issues/2271#issuecomment-7174430434) 的 [#2297](workers/sing-box-2271.md#普通-vless-grpc-与-tls-2297) 已独验固定 [controller-2273-dual-core.17](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.17)。所选普通 sing-box VLESS gRPC 服务名可与原 TLS 组合，正常中文更新本地/显式 Save/同库新进程重开原服务名及目标 Node 证书/私钥引用。原同次 Frozen/renderer 同时输出原 transport.service_name 与 TLS 引用，在所选节点官校；同次 saved 选定 Binding/成员的 raw/Base64/Xray JSON 同时保普通服务名（空仍空）、TLS、显式端点/SNI/可选叶 pin。前导 / 与首尾空白原保存规则不变，不可无损导出仍按 transport.service_name 拒绝，无附件；不降明文或隐式增加信任，私钥留节点。 PM 固定 .16 真表单/Compile400 反证、两独立合成 SSH 目标/两身份三 Binding、同 DB/key 中文保存重开与真实所选目标官校、同源三格式下载；7 个实际合成请求（3 成功，4 预期拒绝），实际固定 TLS/h2 与服务名/信任/接收端证明，非正式应用或公共信任。产品 aac4bdff1c3bbe82bdb0b513c10a3a0af82622c4，安装资产 793265114 / 80,533,184 B / SHA256 170e2faa852080dd240f17f116e01d301ccf93255f49cab05af19f6c262f749a，6 个发行资产实际官方 HTTPS 字节读回相同。 原 .16 WS+TLS、.15 direct 源IP、.14 DNS、Xray/身份/Binding、正式 Push503、可恢复节点 A/稳定用户 B、实际施限、真实应用修订与同修订中心代理保持；无新 VM/NAS/现场或 Node 组件。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.17/grpc-tls-verification.json)。

直属 [5553](https://github.com/wcyws/xui/issues/2271#issuecomment-7172762035) 的 [#2296](workers/sing-box-2271.md#普通-vless-websocket-与-tls-2296) 已独验固定 [controller-2273-dual-core.16](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.16)。所选普通 sing-box VLESS path-only WebSocket 可与原普通 TLS 组合，原目标节点一对既有绝对证书/私钥引用、正常中文更新本地/显式 Save/同库新进程重开保持。共享 Frozen/renderer 同时输出原 transport 路径和 TLS 引用，按原已保存安全类型在所选节点官校，原同一 Binding/成员的 raw/Base64/Xray JSON 同时保 path、TLS、显式端点/SNI/可选 pin。当版非普通或 gRPC TLS 仍拒绝、不降明文；私钥留节点，客户端信任沿原 CA/SNI 或显式叶 pin，不自动补信任。 PM 固定 .15 真表单/Compile400反证，两个独立本地认证 SSH 目标、两身份/三 Binding、候选同 DB/key 的真实所选目标官校与同源正常三格式下载；7 个实际合成请求（3 成功，4 预期拒绝），固定两端实际 TLS/路径/信任/接收端证明，非正式应用或公共信任。产品 d432e9cfbc2dfd2f5359f02678b359ca86dd40af，安装资产 793081759 / 80,537,319 B / SHA256 bb6f255f66823202f70dca77ad6760bc48fc08451195a1126e4e05131521b2bd，6 发行资产实际官方 HTTPS 字节读回相同。 原 .15 direct 源IP、.14 DNS、Xray/身份/Binding、正式 Push503、可恢复节点 A/稳定用户 B、实际施限、真实应用修订与同修订中心代理保持；无新 VM/NAS/现场或 Node 组件。 [独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.16/ws-tls-verification.json)。

直属 [5545](https://github.com/wcyws/xui/issues/2271#issuecomment-7171518869) 的 [#2295](workers/sing-box-2271.md#普通-direct-显式节点源-ip-2295) 已在固定 [controller-2273-dual-core.15](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.15) 交所选普通 sing-box direct 的中文“出站源 IP（本节点）”输入、原 Save/同库新进程重开/固定官方校验及实际隔离回源。空保原 native 字节，复用原 typed send_through；具体单族 IP 原值生成对应 inet4_bind_address/inet6_bind_address，未绑定另一族按节点系统选址，原 DNS 选择/回退及旧 Xray 保持；未知/非可无损字面值保值字段拒绝。归属与连接实际结果不由中心校验断言，NAT 可改变接收端所见。PM 固定 .14 RED、两合成 Node/两身份 same DB/key、另一所选节点独立，13 个实际普通 TCP 请求（11 成功，2 为预期失败） 消费真实 Compile 原 bytes，27 表仅草稿变化、零 Task/revision。产品 `6bc7567d534af5bef79ffd8c762d7cc84e766f89`，安装资产 `792866001` / 80,536,825 B / SHA256 `092f60723aa3073f8f464c5172dcd07a5b6a9d227f3ea73b02233fa6e714b4e8`，6 资产官方下载逐字核同。原正式 Push503、可恢复 A/稳定 B、真实施限、应用修订、同修订中心代理及完整用户停止点不变。[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.15/direct-source-verification.json)。

直属 [5535](https://github.com/wcyws/xui/issues/2271#issuecomment-7170050845) 的 [#2294](workers/sing-box-2271.md#普通-direct-域名解析地址族-2294) 已在固定 [controller-2273-dual-core.14](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.14) 交所选普通 direct 域名解析地址族正常中文选择、原 Save/同库新进程重开、官方 checker 和实际 native 行为；四个原生值使用节点原系统 DNS 对应 local transport，空值原 native 不变、旧 Xray 不强套、其他非空保值并原字段拒绝。仅 IPv4/IPv6 查询 A/AAAA，缺该族、查询或拨号失败不转另一族；优先两族同时查询并按所选族优先尝试，有另一可用族时可使用该族；literal IP 不经过域名解析。 产品 `69f9b22bae178621d6b7b77deadc72aeda260262`，安装资产 `792698566` / 80,537,048 B / SHA256 `2bc5b8749bb3e10d3baa443d39fdd1674c5600412f7f84cea68ac97d68119ec7`，6 个发行资产官方 HTTPS 完整实取逐字相同。 PM 实际固定 .13 RED、新固定候选同库/独立官方编译原 JSON 15 个实际普通 TCP 请求（11 成功，其余为预期失败），27 表只改草稿且同库重开保持；原业务 A/B/Push503、试用/现场不变。[独立验证JSON](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.14/direct-dns-verification.json)。

直属 [5507](https://github.com/wcyws/xui/issues/2271#issuecomment-7166217465) 的 [#2292](workers/sing-box-2271.md#从已保存观察读取独立运行版本-2292) 已在固定 [controller-2273-dual-core.12](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.12)（产品源327fd085）交付：原真实 Node 历史 raw 及明确合成失败/缺段同库回放、两正常中文入口按独立受管运行来源读取采样版本，未记录节点时刻如实说明，原实例失败/旧可信实例及历史保持。六发行资产实际下载逐字核同，原 .11 不动。[独立验证](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.12/runtime-version-verification.json) · 业务应用、A/B 和完整用户目标未完成。

直属 [5523](https://github.com/wcyws/xui/issues/2271#issuecomment-7168449840) 的 [#2293 所选节点已安装文件核验](workers/sing-box-2271.md#所选节点当前受管官方-core-文件只读核验-2293) 已在固定 [controller-2273-dual-core.13](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.13) 独验并发布：正常中文现版本面板显式读当前所选节点/native 核验各受管路径，含 Xray 旧加载路径，多个实际文件、缺失与未确认分列；原目录、旧 Task、运行采样和草稿保持。产品 `baa7dcdb`，安装资产 `792476746` / 80,536,710 B / SHA256 `7f4544aab84966ca7f3e83b01d75b5e25f0015e265e3694a6204aa7cc77ade2a`，七发行件官方HTTPS完整读回逐字相同。 PM从固定 .12 与新包真实独立本地认证SSH/原官件、两明确合成节点（typed unit/历史为合成）重开/切选6次实际新GET、两旧Task和两观察逐值同、已建未变信任上同DB/key/文件不变；首次主机键记录沿原合同。无 Node/VM/NAS/应用/ARM 现场。[固定包独验](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.13/installed-core-verification.json)。唯一W已 accepted/归档，旧十W保持；完整业务应用、A/B 与原用户停止点仍按原合同。

版本核对在「节点工作区」按所选内核刷新官方发行、查看固定支持和可用初始化配对。在「内核配置→内核版本」按当前所选节点/内核点击「读取所选节点已安装文件」，核 native 架构、固定范围及读取时间，已核验、缺失、未确认各按实；Xray 旧加载绑定只作文件来源。安装原 Task 仍在任务记录，独立于本次文件。sing-box 详情与内核版本面板按同次已存观察显示采样时运行版本和原来源；可信实例保节点采样 UTC，独立运行未记录时明确未知，不借中心时钟或安装/草稿。 [页面操作及来源](workers/sing-box-2271.md#所选节点当前受管官方-core-文件只读核验-2293)

.4 可从「系统维护 → 选择节点 → 代理内核服务日志」选择 `sing-box` 并读取同一独立节点 `sing-box.service` 的 journal 原文及 UTC，独立原生、HTTP 和页面已核一致；不创建任务或改变内核运行状态。普通任务日志仍沿原入口。 [日志操作及证明](workers/sing-box-2271.md#从中心读代理内核服务日志)

固定中心 .5 从「内核配置 → 选节点与 sing-box → 内核版本」显式确认目录内 1.14.4 安装并重读原 Task。前一候选已实质新装官方文件、旧 Xray 运行原样；本固定 c71dec65/.7 候选实际在 sing-box 管理节点取得可信同版复用，文件及运行进程原样。安装、保存与实际应用分别独立，旧 Node 组件不会被暗中升级。[安装收据及独立对照](workers/sing-box-2271.md#从中心显式安装官方内核版本)

在固定 [中文双核管理候选 .6](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.6) 的原内核配置页，普通 VLESS 可选择 RAW（TCP）或 WebSocket，填写路径并正常保存、重开，保原身份绑定与 direct。PM 已从同固定包提取的私有 Alpine 根目录实际运行、以不同输入正常中文页面独验、官方 1.14.4 校验与同原生 path，原 Clients 已保存草稿的 raw/Base64/Xray JSON 三种浏览器下载均逐字对应响应和同一选择身份。同一 .6 固定包在获准 NAS 的现有 Linux amd64 Docker 29.6.2 按原安装器实际 load/run，宿主回环 /nodes HTTP 200、四列表为空；该 NAS 场 SSH 本地转发被明确拒绝，未取得其浏览器。随后 VM22 同固定 .6 的真实 Docker 中文浏览器已读取原在役 Xray 日志，[该现场证据](https://github.com/wcyws/xui/issues/2271#issuecomment-7156370884) 独立保留。新节点/实际应用与代理依各自现场版本和剩余合同推进。[本段合同与证明](workers/sing-box-2271.md#普通-vless-websocket-路径-2281)

固定 .6 现又在新授权独立 Debian 12 amd64 节点 xnode-3 中完成正常中文空库凭据/节点、SSH、显式初始化官方 sing-box 1.14.4 与 .7 节点组件，原任务和独立来宾 Node/实际进程、版本、配置及健康一致。此场中心使用同固定包的私有 Alpine 提取运行；原 Docker 部署证明分别保留。管理配置无业务入站，持久 A/B、实际 Push/运行修订/中心代理仍待；Dashboard 的实际时钟/新鲜度反证及受限库保全见 [独立管理冷初始化](workers/sing-box-2271.md#xnode-3-独立管理冷初始化)。

固定 [中文双核管理候选 .7](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.7) 在原普通 RAW/WS 上增加 VLESS gRPC 服务名。正常中文表单编辑、同库保存/新进程重开、再次编辑；原身份/direct 及其他配置保留，实际生产 Validate 200，固定官方 1.14.4 对三份 native bytes 检查通过。其他 gRPC 高级字段保值拒绝，原静态三格式下载对 gRPC 明确不支持、无附件。其配置独验是固定归档的私有 Alpine 提取运行；随后同一不变资产已在 xnode-1 Debian 12 amd64 实际 Docker 部署，恢复已纳管 xnode-3 的 .6 同库/key 一致副本，通过正常中文「系统维护」选择同节点读取 `sing-box.service`，本次 HTTP/DOM 与独立原生前后日志逐字一致、实际 1.14.4。原 Task、业务六表与原库/key 不变，现场完全归还，原试用及 NAS .6/#2250 保全。没有新初始化、业务应用或代理；官源、A/B 与 Push503 不变。[gRPC 合同](workers/sing-box-2271.md#普通-vless-grpc-服务名-2287) · [固定 Docker 与同节点证据](workers/sing-box-2271.md#固定-7-的实际-docker-与同节点只读日志)

固定 [中文双核管理候选 .8](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.8) 接通 [#2288 普通 gRPC 静态导出](workers/sing-box-2271.md#普通-vless-grpc-静态导出-2288)：在正常中文「客户端 → 已保存草稿（未应用）」按同一绑定选定身份，九份实际原始链接、Base64 与 Xray JSON 下载和响应逐字核同，普通服务名、空串不替换；前导 / 与首尾空白原值保留、三格式明确无附件。固定 Xray 26.11.9 对三份 JSON 检查及合成回环读取成功；原 RAW/WS、资格、Push503、业务修订/Task=0 回归通过。.8 以该固定包私有 Alpine 根执行正常生产中心独验，未另做 Docker daemon 或远端业务应用；原 .7 真 Docker 现场与 Node .7/官方 Core 不变。

固定 [中文双核管理候选 .9](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.9) 接通 [#2289 普通 RAW TLS 节点证书引用](workers/sing-box-2271.md#普通-vless-raw-tls-节点证书引用-2289)：原中文普通 VLESS 明确选择 RAW/TLS，填写目标节点已有一对绝对证书/私钥路径，正常保存、同库新进程重开及同节点 hostname/Profile 原绑定、三次实际原生编译一致。中心只保存引用；本地官方 checker 会读本进程文件系统，不能替代目标节点，TLS Validate 明确 HTTP503 UNAVAILABLE，无通过提示；原无 TLS Validate200 保持。PM 以实际编译原 bytes 在独立合成 Node 根固定 1.14.4 check exit0、受信正确名 TLS1.3 握手通过、错名/不信任 CA 拒绝。TLS 三格式仍 unsupported、无附件，正式 Push503、零 revision/Task。该版仅固定归档私有 Alpine 提取运行，未另做 Docker daemon/VM/NAS 或代理应用；官源/A-B 不变。[独立证据](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.9/raw-tls-verification.json)。

固定 [中文双核管理候选 .10](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.10) 接通 [#2290 普通 RAW TLS 目标节点官方校验](workers/sing-box-2271.md#普通-raw-tls-已保存草稿目标节点官方校验-2290)：原 `ValidateDraft` 合法编译后通过同一已认证 SSH Run 将冻结 native bytes 给所选节点已装、核版本与 native digest 的固定官方 1.14.4，节点本地实际读配对，仅返回安全通过/拒绝/不可用，不回传私钥或诊断。PM 从此固定包私有 Alpine 根以不同输入正常中文空库凭据/两个独立本地真实 SSH 节点和同库重开，四份实际 Compile 与六次实际目标输入同479B/SHA256 `266cf827ce4ba9ae051d006594dbd4a0776856b3db6bb79eddab92281ecd9347`，A 实际通过、B 错配官方拒绝、A 未装503清旧成功/复原通过；原无TLS200、两信任记录/保存态保全、0业务revision/Task、Push503。原表单说明明确先保存再校验。不新增 Node release、VM/NAS/Docker daemon 或应用，不证明公网信任/arm64现场/代理；八固定资产实际下载逐字核同。[独立证据](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.10/target-tls-verification.json)。

固定 [中文双核管理候选 .11](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.11) 接通 [#2291](workers/sing-box-2271.md#普通-raw-tls-所选身份静态客户端下载-2291)：原 Clients 正常所选身份同 Frozen、手填显式端点/SNI 或同源 hostname 绑定，原 raw/Base64/native 三格式、当前资格及片外原 unsupported 保持。同 .10 已保存双身份/Binding 经同库/key 正常中文重开，12 项实际原件下载、5 项明确无附件；最终四原因中文、原码/路径与消费者原件逐字核同；固定实际本地 TLS 客户端与合成服务信任/访问及拒绝独验按同内容复用，原保存/资格/Push503、零业务revision/Task。 固定 Xray26.11.9 无显式 pin 时按默认内置 CA bundle 与服务器名验证；私有 CA/系统信任由客户端另行明确配置。原显式单叶 pin 的匹配是独立信任（不再要求 CA/名称均通过），错 pin 拒绝；不自动补 pin、useSystemCA、allowInsecure 或任何信任/证书文件，不输出服务端 证书/私钥路径。 [独验证据](https://github.com/wcyws/xui/releases/download/controller-2273-dual-core.11/raw-tls-client-verification.json)。

## Xray 26.11.9 与内核版本目录 #2275

中心按两种内核各自的官方记录查询可发现版本。已验证项目才进入对应安装计划，节点架构与用途分别固定官方归档及程序的摘要。用户从原界面显式安装、保存和下发；节点现场和中心探针分别报告实际版本。Alpine 包由固定运行底座和固定客户端构建。用户入口、已经实测的组合与单次版本更新步骤见 [#2275 实现与实测](workers/xray-26-11-9.md#固定包与独立验收)。

Xray 26.11.9 的固定 Alpine 中心与 Node 组件 .3 已发布。 [固定包与部署命令](https://github.com/wcyws/xui/releases/tag/controller-2277-alpine.2)

## 正常 Xray 版本安装与显式更新 #2165

integrating PM07-2165 直属稳定 SUPERVISOR，唯一结果合同 [normal-core-update](workers/normal-core-update.md)。保持26.7.28，限定新增26.9.9；安装、局部目标/Save、实际Push分别有来源。共享Apply在原连续owner选择可信已装目标，保持唯一cfg和当前A/最近B/expiry；跨binary先取得旧可信pair/source，失败仅原一次旧pair恢复。实现、材料、PM不同输入亲验、同一产品PR/current/catalog及资源收口全部完成才交付。

正常生产链和PM独立现场已通过：一次可信安装/复用保旧运行，原Save仅改目标，显式Push配真实binary/hash/loaded唯一cfg、完整source/maps/三身份/Running/同次receipt；两P0当前A/B/expiry、受限重建/新Agent不继承旧确认、checker失败零Stop、一次旧pair恢复当前限制及同DB-key新Controller/browser回看闭合。必要Go/CLI转发/完整REST/Web、正常嵌入SPA与两架构CLI/Agent构建通过；amd64现场、arm64仅构建，原root/chroot和材料失败保留。完整验证与复现入口见[唯一合同](workers/normal-core-update.md#当前验证与收口边界)，产品/current/catalog由[唯一PR2166](https://github.com/wcyws/xui/pull/2166)交付。

本题原件和正常服务保全已独立核：Worker和PM各144份独有原件/双SQLite，私有运行串行、先限后写、零OOM、精确释放。上级v7配对432MiB/560MiB门槛与128MiB启动余量，PM实际498样本peak347303936bytes；Worker原448MiB记录按历史保留。唯一Worker已完整交付并自然退出，PM负责实际合并、正式验收与归档；精确终态落原Issue/消息箱，不从历史阶段推完成。当前稳定SUPERVISOR不变，本题全部收口后不另派独立能力，用户手动安排Supervisor继任。

## Task反馈生产接入 #2018

原Push在upload/apply/有限observation/finalize及结果写入处调用共享Feedback，安全system记录与Task阶段持久到同caller库。反馈失败保cause，仍尝试原必要Apply/Finalize/结果，不回滚已应用事实；runner最后写终态。原#1789/#1823整体回包、failed/unknown、有限确认及恢复边界保持。正常Tasks/SSE与真实双Node/新DB-key亲验由 [PM00唯一任务](../PM00/workers/task-feedback.md#pm独立验收)记录；未接远端stdout/stderr，永久ownership不变。


当前 #1823 在本次 Push 原有一次 observeUnknown 中消费同次 SSH/CLI 关联的完整 runtime_confirmation；匹配私有 plan 的 Node/revision/Core 类型与版本、boot/时间和安全 limits 后调用原 applied writer，结果保存成功返回 nil，使 runner 为 succeeded/applied。正常 ApplyReceipt 与确认是两种证据，真实失败/partial 不被确认覆盖；DB/payload 错误保 cause。旧 Task 九字段、opaque payload、最新 Draft 和 counter/raw 保持。完整合同及验收进度见 [本次运行确认合同](../PM09/workers/runtime-confirmation.md)。

- 建议波次：Wave 3
- 前置契约里程碑：共享 Bundle v2 已交付，PM08 在其上继续完成 Apply
- 范围规模：18 个 Function ID / 66 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现Core版本发现、中心部署计划、Bundle、显式Push与应用结果/恢复API。

## 边界

**负责：**
- `internal/contracts/bundle`（唯一落盘负责人）
- `internal/controller/coreversions`
- `internal/controller/deployment`
- `internal/controller/httpapi/deployment`
- `internal/controller/httpapi/slots`

**不负责：**
- Node 侧运行配置应用
- Xray IR 字段定义
- UI 页面

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- PM08 对 Bundle Apply 语义的评审；Wave 3 编排阶段再消费 PM08 node deployment command contract

**主要交付：**
- 实现Core版本发现、中心部署计划、Bundle、显式Push与应用结果/恢复API。
- 已交付的最小 `manifest/apply-result` contract 包含 schema/version、目标Node/本次配置标识、Core metadata、opaque Core JSON、可选独立策略和逐阶段真实Apply结果。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

0. **共享 Bundle contract** — core-neutral、不新增 Function ID；PM07 已落盘，PM08 消费；完整 Apply 仍在后续链路
1. **Core版本与Push计划** — C18-F01, C18-F02, C18-F03, C18-F04, C18-F07, C18-F08
2. **部署编排与回滚** — C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08
3. **Deployment/运行配置 REST adapters** — C02-F22, C02-F24, C02-F33, C02-F34

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 4 | C02-F22, C02-F24, C02-F33, C02-F34 |
| C18 | 6 | C18-F01, C18-F02, C18-F03, C18-F04, C18-F07, C18-F08 |
| C19 | 8 | C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- 最小 Bundle contract 无需等待 PM08 实现；由 PM08 评审语义
- Wave 3 deployment 编排依赖 PM08 node deployment command contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

既有 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；这些是来源证据，不代表本次重新阅读了外部源码，也不覆盖当前产品裁决。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 版本与安装布局 | `XTLS/Xray-install` | 版本发现、systemd、目录 |
| 配置测试与进程参数 | `XTLS/Xray-core` | 权威运行行为 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 后续依赖

共享 Bundle v2 与现有 Node 直接消费者已经交付，不重复派遣 #1171。PM17 同次 `CompileFrozen`、typed 不可变 revision repository 和 `CreateRevision`，PM06 `BuildDeploymentBundle`，PM10 四字段 `BuildCollectionPolicy` 均已交付。[#1474](workers/c19-f01-collection-bundle.md) 已从持久 revision 与显式 A 装出同次 Core JSON 和四字段 collection policy。PM10 [#1494](../PM10/workers/c23-f09-matched-policy.md) 已交付真实 B 资格与 A bytes、同次成员/协议的完整匹配文档和本 PM07 薄 Bundle 直接消费，已在 [PR #1497](https://github.com/wcyws/xui/pull/1497) 通过 PM10 固定 head 验收。#1789 生产接入及本次证据见当前状态和 [task](workers/center-push-1789.md)；只据本次整体运行/限制成功回包推进 applied，Draft 保存、编译预览、Bundle 或旧运行行均不足。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- 输入为目标 Node、中心本次配置标识、Core类型与目标配置、需要同步的独立策略；PM17提供持久化内容，PM05/PM06编译，PM03传输，PM08检查并应用。
- 保存与 Push分开。Push冻结本次内容后才发起部署；[正常 Relay](../PM11/workers/normal-reality-relay.md)在同库一个 Tx 冻结 link/两端，通过 PrepareFrozenDeployment/CreatePreparedTask/ExecutePrepared 复用原 TaskRunner/单 Dispatcher/shared SSH。landing 实际 Apply/Finalize/result 持久 applied 后才同步 source；不排子队列等待自己，source 失败保 landing 事实，unknown 不重放。节点只有一套运行配置；不提供用户 A/B Slot选择、切换或双槽管理流程。
- PM07唯一维护 `internal/contracts/bundle`。Bundle不再以 Node/Slot A/B与 `SwitchAfterApply`定义目标；v2 精确 wire、目标校验及结果词汇见 [#1171 接口与交付证据](workers/bundle-single-config-1171.md)，旧协议不兼容。
- 结果至少表达目标 Node、本次配置标识、实际运行配置标识、阶段及真实应用/恢复结果；检查失败不提交有效配置或策略，确认运行结果与已知限制后才能成功。本轮 #1789 正常回包按本次 node/revision/运行/限制配对推进 applied；丢回包通过既有 PM09 snapshot/parser 读取并保存本次待核标识与观察/错误，持续 unknown，不据旧 confirmed 行确认成功、不自动重放。此为 #1789 原交付边界；当前有限确认由本页 #1823 合同承接，原获准债及退出条件见 [task](workers/center-push-1789.md#首轮-provider-反证与-unknown-边界)。
- PM10唯一提供策略文档；重复Push、切换Core进程或应用失败不得清零用量或绕过已知节点/用户限制。
- #1474 的既有子片 `BuildCollectionBundle` 只从已持久 `NodeRevision.RevisionID/Frozen.Compiled` 和显式 `NodeQuotaPolicy` 组装同次 Core+四字段 collection Bundle；策略原 mode 与三组 final maps 保持原序。该固定历史证据不承担完整资格/额度或 Push 成功证明，兼容入口继续保留。
- #1494 已交新 `BuildMatchedPolicyBundle(ctx, revision, quota, eligibility, now)`：同一已持久 revision 的 Compiled、显式 `GetNodeQuota` 结果与 PM10 真实 `ClientEligibilityService` → `BuildTrafficPolicy` 普通七字段、可信 Relay 扩展九字段的严格 JSON → 既有 `BuildDeploymentBundle`/Bundle v2。旧 `BuildCollectionBundle(revision,quota)` 保持四字段采集兼容及原显式 Apply/store 可用，不作为完整限制；新完整读侧拒绝四字段。新函数只做薄装配、失败 nil Bundle/%w；无 DB/SSH/重编译/第二策略真相。PM10 为本片唯一 integrating owner，永久 PM07 owner 不变；Node Apply 之后仍需运行与执行确认。
- #1789 的 `Service.PrepareDeployment(ctx,nodeID)` 一次消费保存的 Draft/身份并持久 revision，以同库 A/B 生成匹配 Bundle；`PushNodeConfig` 接受前冻结私有执行输入，持久 `node.push` queued Task 后由生产进程执行，后续编辑不改变本次输入。Task 公共九字段保持，payload 只存安全结果；正常进程退出取消并收完已接受任务，再关闭共享 SSH/DB，遗留任务写 unknown 而不重放。接口见 [API_COMMANDS](../../catalog/API_COMMANDS.md#c02-f22-中心-push-生产入口1789)。

## 当前状态

- **本次能力结果**：[中心保存到真实 Push 与已应用确认 #1789](https://github.com/wcyws/xui/issues/1789)，integrating PM `PM07-1789`，由唯一 [产品 PR #1790](https://github.com/wcyws/xui/pull/1790) 交付代码和必要合同。PM在产品代码头 `7884d260` 独立亲跑HTTP/Task→同库保存冻结/revision/七字段策略→真实SSH/SFTP/CLI/UDS/RunAgent/官方Core→整体回包→applied，受影响回归148顶层PASS、0 SKIP及2项shutdown race PASS；实际结果/边界见 [task](workers/center-push-1789.md#pm独立验收与终包)。Supervisor `sup1789-scope-unknown-02` 的获准债继续保留：丢回执真实snapshot只存观察并保unknown、不据旧confirmed行推进applied、不重放；PM09（必要PM08）提供现场运行/限制读取后由PM07消费确认。
- **本任务生命周期**：唯一分支 `codex/pm07-center-push-1789` 从fresh main `ee536b0c`，唯一 Worker `WORKER-PM07-1789` 初始及实际 `gpt-6.1-sol/max`，never/dangerFullAccess；跨域临时授权不改永久owner。Worker thread `01a0fd7a-d272-7922-822f-1557f8388c1d`/原turn `01a0fd7a-d35a-7ce3-9300-264fd023e944` 已自然completed/error=null，最终代码 `9c2320cb` 经PM按消息558独立验收accepted；文档精确同步均已实际集成/读回。创建回执及原日志保存在PM assigned `.local`；真实merge/归档/干净工作树与任务分支回收的精确终态统一见 [tracking #7 最终包](https://github.com/wcyws/xui/issues/7) 和PR，PM由Supervisor验收归档，不唤醒历史角色。

- **Bundle 已交付**：[PR #1172](https://github.com/wcyws/xui/pull/1172) 合并 `949124c7016fdb3bf3b236a801ffdf133675a53d`，完成 BUNDLE-CONTRACT + N08-F02 及直接消费者迁移；[Issue #1171](https://github.com/wcyws/xui/issues/1171) 已关闭。共享 Bundle owner 仍为 PM07，Node target owner 仍为 PM08，未新增 Function 或调用边。领域 tracking 为 [#7](https://github.com/wcyws/xui/issues/7)，其中旧交付回执只证明对应版本。
- **单运行状态与读取基础已交付**：后续 [PR #1184](https://github.com/wcyws/xui/pull/1184) 合并 `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`。v6 前向迁移已以 `running_config` 替换 `core_slots`，旧 SlotRepo/GetSlots/slot.list 与 A/B collector 已由单运行状态服务、`runtime.status` 和 PM09 collector 替代，不保留旧 API 别名。历史 migration 身份保留；唯一旧 active 元数据仅作 unknown 来源，不冒充已确认运行。
- **消费边界**：PM08 已有 Bundle target、提取、候选配置检查与 policy 存储；运行状态仓库消费共享 RuntimeState/Status，状态服务供 IPC 与 PM09 读取。结果 DTO、仓库 Upsert 和语法检查均不证明真实配置已运行，policy 落库也不证明限制已执行。
- **本轮已验收子片**：[C19-F01 同次 revision 与 collection Bundle #1474](https://github.com/wcyws/xui/issues/1474) 在唯一[产品 PR #1477](https://github.com/wcyws/xui/pull/1477)；固定产品 head `a9f1ef098eb6e56484eba7fa5ef1b5f1c3f88e96`，PM07 [独立验收](https://github.com/wcyws/xui/pull/1477#issuecomment-5816007836)通过真实同库→wire→Node 读取与错误零产物定向证明。正式 PM `PM07-1474` / thread `01a0d3bf-2b25-77e1-9cee-4be2603b24a0`，唯一产品分支 `codex/pm07-c19-f01-collection-bundle`；Worker `WORKER-PM07-1474`/thread `01a0d3c6-b623-7a82-9a22-c19d66dfd2a2` 已 accepted、自然 final、归档并回收干净 detached 树。接口、Reference、精确证据与生命周期见[本片 task](workers/c19-f01-collection-bundle.md)；PR/Issue 最终状态见[tracking #7](https://github.com/wcyws/xui/issues/7)。
- **Node 生产 Apply 入口可消费**：PM08 [#1779 / PR #1782](https://github.com/wcyws/xui/pull/1782) 已接通真实 CLI→UDS→RunAgent registry→同库 Apply/F01/F05→实际 Core→CLI，串行接收/应用/恢复，候选与恢复执行报告保留，整体失败非零；详见下述入口交接。此能力消费已预备的 canonical config、Node state、binary/唯一 config/service 和显式 API。
- **后继范围**：丢回执后的有限现场确认已按 #1823 通过独立生产验收；完整 compiler/Profile、Bootstrap 的生产输入衔接不在本题。#1789 真实 snapshot 只保存观察并保 unknown；后继 provider owner 为 PM09（必要 PM08）、consumer 为 PM07。正常 Push 的同次整体回包与 applied 生产链已独立验收，不能将它扩大为全部未知状态恢复或 Bootstrap 完成；节点 state、计数/raw baseline、配置/二进制、既有 collection 兼容及必要失败恢复能力继续保留。

旧文档专项 [#1303](https://github.com/wcyws/xui/issues/1303) 的[第二轮报告](DOCUMENT_REVIEW_1303.md)仅作既有证据，本轮不恢复该任务或旧 Worker。

## 本片下游交接

caller 先用同一次 `CompileFrozen` 的整体经 `CreateRevision` 保存，再显式 `GetNodeQuota(ctx, revision.Frozen.Compiled.NodeID)`；成功后调用 `deployment.BuildCollectionBundle(revision, quota)`。返回 Bundle v2 的 manifest 使用该 revision ID/node/Core/version，两个组件分别是原 final Core JSON 与严格四字段 collection policy。缺 Node A 原样停止于 `GetNodeQuota` NotFound；本函数错 Node/mode/maps/Core JSON 返回 nil Bundle 并保 cause。下游只能把它当同次 Bundle 组装输入，不能据此宣称资格、额度、实际 Core/maps 配对、Push、Apply 或 applied 完成。

后继 #1494 的完整匹配调用另传 `ctx/now` 与真实资格 reader，`BuildMatchedPolicyBundle(ctx,revision,quota,reader,now)` 才产生原四映射加 `node_quota_bytes/client_eligibilities/inbound_memberships` 的七字段策略。A=0 只透传；拒绝 Client 不从成员删除。此接口已在 [PR #1497](https://github.com/wcyws/xui/pull/1497) 固定 head `ff8354cc` 经 PM10 真实 A/B→Bundle→Node 单例重开验收，不覆盖上段 #1474 固定四字段证据，也不宣称完整 Prepare/Push/Apply。

### #1779 Node 入口交接

上传完整 Bundle v2 后调用 `xnode deploy apply --json --bundle /absolute/path/bundle.json`；唯一 payload 为 `bundle_path`，socket 来自 canonical Agent config。Agent 使用同一已迁移 Node DB、生产 runtime、配置中的 API 和本次时钟，从已加载 `xray.service` 的明确 binary/唯一 config 绑定及必要 `/proc` 核验取得实际目标。每次独占窗口复制上传原字节为私有 received，Apply/保留来源只用同次字节；上传源不删除。Node 前提与精确 wire 见 [PM08 当前合同](../PM08/README.md#生产入口与-pm07-消费)、[API_COMMANDS](../../catalog/API_COMMANDS.md#deployapply-生产入口1779)。

CLI stdout 是原单帧 CommandResponse NDJSON。`data.apply` 保原 nodeId/revisionId/runningRevisionId/core_type/runtimeState/status/stages；`data.enforcement` 保候选报告的 Actions/Recorded/Complete 等原字段；可省略 `data.recovery` 保真实恢复安全投影，`data.failure_phase` 保实际阶段。只有整体成功才 ok=true/零退出；恢复、记录或单个阶段成功仍可伴 ok=false、稳定安全 error 和非零退出，候选部分报告不能丢失或替换为恢复报告。内部 Plan/完整配置/认证/策略不进入公共结果。

Node 每请求 Previous=nil，不跨调用缓存成功收据；read/binding/checker 拒绝可能保旧文件/策略/计数却返回 unknown/空 running ID，不能用旧行补证据。断连/运输或协议失败不证明节点未执行，unknown 不证明完成；本轮中心实际 snapshot观察仍保unknown，不能自动重放或推进 applied。#1789 已接通 Prepare/Push/Finalize 的生产消费者；现场运行确认的后继读取边界见当前任务。PM08 的一个真实核心场景独立覆盖成功、前置拒绝、候选部分失败与实际恢复、两个请求串行及不可变 received；busctl/systemctl 受控以隔离宿主 daemon，官方 Core/process/proc/API 和生产 Agent/Apply/同库均实际执行，不冒报实际宿主 systemd或完整 compiler。

## 接口与任务证据

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [center-push-1789](workers/center-push-1789.md)
  - [bundle-single-config-1171](workers/bundle-single-config-1171.md)
  - [bundle-core-neutral-correction](workers/bundle-core-neutral-correction.md)
  - [c19-f01-collection-bundle](workers/c19-f01-collection-bundle.md)
