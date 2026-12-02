# 所选节点的首次快速部署

[管理目标 #2343](https://github.com/wcyws/xui/issues/2343) · [Worker #2346](https://github.com/wcyws/xui/issues/2346)。PM07-2343 集成与独验，W07-2346 为唯一执行者。采用 gpt-6.2-astra/medium，因表单、两次读取和真实上传须跨层判断。首段先查 xnode-1 已安装内核/版本、管理身份与原试用，选可真正运行的内核。其余在售内核及全部旧高级编辑、导入导出由 #2343 继续交付。

## 用户操作与材料

从节点列表进入 /nodes/:nodeId/xray，明确目标别名、内核及版本。首次空草稿有可编辑的有效设置，通过正常界面取得缺少的必要输入，管理身份、密钥、绑定和节点事实按真实来源取得。把已有能力放回基本、协议、传输、安全和高级等相关入口。中心保存后能重开。核对所选节点的实际将发 Core JSON，确认时针对该次输入；数据变更影响下发时须重新核对。保留普通 Push 等既有调用合同。取消或只保存不能应用。原 Task 读取同次目标、阶段、实际运行修订及结果，明确失败与未知。

生产路由的 BuildController → C02-F20 → C10-F06 CompileFrozen 与 C02-F22 → PrepareDeployment 两次读源。前者以草稿、绑定和 Client 为输入，真实 Push 还经 PrepareFrozenDeployment → CreateRevision → GetNodeQuota → BuildMatchedPolicyBundle → BuildDeploymentBundle → Dispatcher → SFTP/CLI/Apply/Finalize。core-config 使用当次 Compiled.JSON，资格和额度另入 traffic-policy。须进一步核实际运行入口装配及所有覆盖消费者，避免普通草稿响应与真正 Push 有别。PM 在 da9be1c7 亲跑 TestBuildControllerComposesDraftCompileThroughProductionRouter 通过，证明普通草稿路由。它未覆盖实际上传。

从已发 0.2.0-alpha.2 的用户数据与正常入口实现。写入限 web/src/pages/{XrayPage,DeploymentsPage}.tsx、web/src/features/xray 及部署特性、必要的 web/src/api 自有成员，直接 internal/controller/{drafts,deployment,httpapi,app}、internal/xraymodel/compiler 与对应聚焦测试。共享 API 只改本功能成员；全站公共样式/节点列表交 PM16，节点行深链已有约定。不动 SSH 接入策略。测试材料和受限证据在各自 .local，新增可复跑说明/脱敏证据索引写回本文件。删除业务代码、兼容流程先依用户规则沿 PM 上报。单产品分支由 PM 集成，没有第二 PR。

Worker 交可运行入口及其输入、独立测试身份的创建前提、浏览器桌面及手机宽度实图，核保存和取消无下发、变更触发重核，以及预览与同次实际上传的 core-config 对照。原 Task ID、节点和实际运行修订对照、试用/服务/配置归还核对写明。PM 用不同输入从正常界面亲跑一条关键路径，在提交上核模板移植、旧功能可达、接口和证据。原始 JSON/库/密钥在受限目录；公共记录用去敏信息。xnode-1 分时单写，先由 PM 核保管再安排 Worker，开发及本地对照可立即开始。不得占用另两台 VM、旧 NAS 试用或其他项目。首段交付时 PM 对照剩余完整目标，履行有限续任或同任务交接。

## 取得与直接复用

PM 已取得 da9be1c7 对应任务正文、#7 和用户原文；2026-12-02 实际集成 #2344 到 85d81f4ce45b9065511e0fa9e0f01a295c1e29c3。适用合同是 PRODUCT 的产品定义、Controller 运行、中心保存与节点应用、Node 修改、Core 扩展，ARCHITECTURE 的单一生成路径及 FUNCTION_CONTRACTS 的 C10-F06/C02-F20/F22。参考来自 MHSanaei/3x-ui@267379456ae3bcedbd148d4b158cb72b792ddfc2，原始入站实图和源码在主管提供的 dec02-ref。PM 实看 inbound.png 的分区表单、页签和动作，以及 InboundFormModal.tsx 的 tabForValidationPath、受控活动页与高级区和 InboundFormModal.css 的分组布局。Worker 移植适用行为和样式，保留 GPL-3.0 许可、署名和实际文件对应，业务字段沿 XUI 合同。PM16 管理外层布局。Worker 在本节补实际取得版本、代码落点、适配差异与运行收据。

### 所选节点内部表单与编译接线

W07 从 detached d380c2e1 取得 #2344，随后快进至 PM 的 a8673cf1（含 #2347），保留在制修改。后续关于中心界面的裁决限定 3x-ui 仅用于**已选节点内部**。节点清单、中心导航与跨节点部署页归原 owner。Worker 对应的全局用户原文与产品合同由主管集成，接入 SSH 设置继续归接入 owner。

现场实装 Xray 26.9.9/amd64。节点列表原“内核配置”链接进入同节点，标题取已保存别名和地址，完整 ID 在草稿详细信息。空草稿可从“首次配置 · Xray”读取该节点已核验的版本文件，或手填目标版本；API 地址取节点初始化值。VLESS/TCP、无 TLS、直接出站、可编辑监听地址与端口进入本地草稿，再显式保存。3x-ui 固定提交 267379456ae3bcedbd148d4b158cb72b792ddfc2 与实查上游 HEAD 相同。对照提供的 inbound.png、InboundFormModal.tsx 中 buildAddModeValues、activeTab、tabForValidationPath 和条件页签，移植至 FirstXraySetup、EditorTabs 与 XrayPage，沿 XUI 已有 appendInbound/appendOutbound、独立 Client/Binding/API 和各原编辑器；高级、导入导出、版本、跨节点复制与中继沿原入口。EditorTabs.css 移植 InboundFormModal.css 的 panel/flex 间距与 768px 适配；上游与 web/src/LICENSE.3x-ui 逐字相同，该许可证由现有 Dockerfile 打包。上游 sniffing、流量重置和面板部署选择不承担 XUI 对应业务。

正式 Dockerfile → web/build-production.sh → cmd/xpanel-controller 的 buildControllerGeneration → BuildController：原 DraftCompiler 和 NodePusher 共用同一 PreviewService，build 后 NewProductionNodePollingScheduler 配置轮询；relay/export/diff 各自沿原 frozen consumer。原草稿编译返回 14 字段，原 Push 仍接受空对象。新增同 Node 的 GET push/review 由部署服务调用真实 CompileFrozen，只读返回目标、Core/版本、最终 JSON 与 SHA-256 核对值；POST push/confirm 使用同服务重新冻结，比对目标与完整 Core 内容后将**本次同一个 frozen**直接交 PrepareFrozenDeployment。变化即 409，无 revision、Task 或上传；编译错误直接返回。CreateRevision → 节点额度/资格 → BuildMatchedPolicyBundle → BuildDeploymentBundle 使用该编译结果，traffic-policy 单列。实际 dispatcher/SSH/SFTP/CLI/Agent/Finalize 沿原链，202 返回原 Task；浏览器以其 ID 打开现有详情。Node 执行额度/资格时还会从接收组件生成有效运行配置，本题的完整 JSON 比对对象为实际上传的 Core 组件。

### 从已保存节点复跑

1. 按项目正式方式 `bash web/build-production.sh`，为独立中心提供自有 DB、配对密钥与 HTTP 端口。从已保存的受管测试节点开始；Node ID、SSH 凭据与受信主机键必须对应这个管理现场。不要拿另一个中心随机登记同 IP 后用不同 Node ID 对原账下发。
2. 节点清单 → 该行“内核配置” → “读取此节点已安装版本”，输入与 Agent 一致的管理 API 地址、选择空闲业务端口，使用这组设置、保存草稿，再重开核对。通过原“客户端”创建独立 VLESS 身份（独立 UUID、稳定统计身份），绑定刚保存的同节点入站并启用。通过“设置节点额度”和“客户端额度 B”保存所需策略与启用状态。本次现场前置以同一正式 HTTP 服务创建独立 Client、额度和绑定，配置、保存、核对、取消、显式应用和任务回读则从真实浏览器操作。
3. “快速部署 · 核对配置”查看完整 JSON，可取消。另一个窗口改动该身份的 UUID 后确认应要求重新核对。用新核对内容确认一次，跟随同次受理 ID 到“本次下发结果与节点回执”，比对目标、阶段、目标修订与实际运行修订。核对上传取该节点 `/var/lib/xui/inbox/<revision>.json` 的 `components[kind=core-config].json`。

### Worker 实测及证据索引

- 本地正式 Controller/SQLite/Chromium 跑通默认值、Save/重开、真实绑定身份进入 Core、取消。同节点 UUID 变化后返回 409，Push Task 数为 0。生产 router 聚焦用例 TestReviewedPushRejectsChangedIdentity 另核实际 revision 和 Task 均无新增，TestBuildControllerComposesDraftCompileThroughProductionRouter 与路由聚焦测试通过。前端 build、普通 DeploymentsPage 和 sing-box TLS 聚焦回归通过。历史 XrayPage.component.test.mjs 全脚本第 294 行断言要求 GET 的 options 显式含 signal: undefined，在未修改 a8673cf1 同样失败；其后断言未由该脚本验证。
- xnode-1 最初已有单条 running_config、4 条 traffic_counters，另有现行策略与执行记录。按交班先停止服务保全原 var/lib/xui 与 etc/xui/core，在隔离目录用正式 xnode init 初始化新中心生成的 Node ID，管理配置由同一 compiler 产生，无旧身份导入。现场浏览器从节点列表进入，实际核验 26.9.9，API 127.0.0.1:32885，VLESS/TCP 35467。保存后重开，取消返回时零 Push；显式确认返回 Task `c269e94d1e08e6247561e8b49b803848`，Node `2bf759e395864bd62f2d8f8bbce42166`，终态 succeeded/applied。回执中目标与运行修订均为 `76892eb90662d9f6a23815ede14d5b12`。浏览器显示的完整 JSON、同次 review 响应和实际远端 inbox Core 结构相等，规范化后 SHA-256 为 `17e00e324752f76f084c00f783714fd3dad3ef78b50bcca5298229bd2c29d047`。
- 应用后用同一官方 Xray 26.9.9 客户端、该次身份及同一入站经 SOCKS 请求 HTTPS generate_204 得到 204。额外将 HTTP 目标设为节点自己的 System 内网地址时未得到响应；原试用直接访问正常。还场先停止测试中心，归还原目录 inode（含原账），core/agent 配置和两份 service 文件校验通过；新 SSH 连接、Xray/Agent/SSH active、Agent DB/core healthy、原 System HTTP 200。Worker 已清除在 VM 创建的隔离目录并明确交回 PM 单写权。
- 本地材料根为 assigned worktree 的 `.local/w07-2346/`。本地脚本 local.cjs、local-result.json、现场前置 field/setup.go、浏览器 field/proof.cjs 可按上述独立输入重跑。可分享的现场图在 field/first-{1280,390}.png、field/review-redacted-{1280,390}.png、field/result-{1280,390}.png；核对图遮盖了身份。field/result.json、field/return.txt 为脱敏读回。完整 review、上传、Task、DB 与专钥依赖只在受限目录取证，PM 用不同输入独验。现场实测后对普通 REST Push 的不透明 Task 兼容、GET 缓存头、sing-box 校验页签及基本表单复用做了局部收敛，实际 VM 只应用上述一次。

本任区间已到首个可用内核的用户路径与材料交付点。剩余产品目标含其余内核、管理 UI 整体交付，接续由 PM07-2343 在原 #2343 决定；Worker 保留 #2346 同任务返修及本次 commit。独验、产品合并及正式收口由直属 PM 登记。

### PM 独立验收

PM 将 95d062eb 集成至产品分支，自行构建正式嵌入 SPA 的 Controller，以独立中心库、密钥、逻辑节点、Client 和端口 32943 操作实际 xnode-1。由节点行进入“PM 独验节点”，读取实装 Xray 26.9.9，修改端口，保存后刷新。独立测试身份、额度和绑定通过生产 HTTP 建立。浏览器核对完整 Core JSON、取消、再次核对和显式应用。实际受理 Task 为 56fda050bcc3f49cd70ce36f86fee863，运行修订为 70fa0c142eccd3d43a75c93188096823。页面 JSON 与从实际远端 inbox 读取的该修订 core-config 作完整结构比较，Node 的 running_config、原 Task 和回执运行修订匹配。结果页点击“查看节点运行确认”返回同一 Node 的详情。源码中的内部成功状态在公共 Task API 显示为 succeeded。此前 Worker 本地修改身份后 HTTP 409、零下发已核；PM 定向 Go 测试通过。该版没有改动存储 schema。

[桌面首次设置](quick-deploy-2346/xray-desktop.png) · [390 像素原任务结果](quick-deploy-2346/xray-mobile-result.png)。截图为首段集成时的中心；之后的中心工作区由 PM16 按 #2349 交付。PM 核对原 state/core 目录 inode，复原配置与 unit 文件摘要一致，独立 SSH、Agent DB 和 Core 健康、原 System HTTP 200 且页面 SHA 与进场相同。完整编译、浏览器、实际上传和节点观察在项目受限目录 pm07-quick-deploy-2343/pm-acceptance。唯一老页面测试的原基线失败沿 Worker 记录保留。

### 后续责任

首段 Xray 已独验。所选节点其余在售内核、其高级/导入导出入口与新中心集成继续归 #2343。已取全局 #2344、#2347、#2349，PM 合同集成分别为 85d81f4c、a8673cf1、64db6347。中心 Portainer/Beszel 与中文同类参考归主管和 PM16，节点内核表单可复用 3x-ui。节点行沿 /nodes/:nodeId/xray，结果依据原 Task.node_id 返回 /nodes?detail=<id>。
