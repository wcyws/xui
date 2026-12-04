# XUI Reference 项目使用说明

Reference 用来回答具体产品或实现问题，不是第二套需求。默认启动不通读参考仓库；涉及实现细节时，所有 Role 按 [参考项目与提问顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际读适用源码、模板与调用流程，再结合 XUI 择优并记录依据。

## 入链与返回路径

Reference 不另设启动链或 Reviewer 审批入口；Reviewer/PM/Worker 沿自己的 Role route 进入当前任务，再依据本文件功能映射定向阅读。
项目总入口 [`../README.md`](../README.md) 不要求默认加载 Reference。

完成定向研究后，返回 [`../catalog/reference_manifest.yaml`](../catalog/reference_manifest.yaml) 核对实际
checkout/commit，并把采用或不采用的结论落到 owning PM 文档或对应 current contract；历史 Reviewer 结论
按 [`../archive/README.md`](../archive/README.md) 精确追溯。Reference 观察不能直接覆盖用户最新裁决、
current catalog、fresh 代码或 Git/GitHub 事实。

如果问题来自原始 v2.0 函数合同或调用图，先回到
[当前函数合同](../catalog/FUNCTION_CONTRACTS.md)及[字段细节](CONFIG_FIELDS.md)查询有效产品事实，再用本文件选择外部项目；
原始规划与外部 Reference 都是证据来源，不是 current 执行状态。

## 源码位置

```text
reference_projects/<owner>__<repository>/
```

外部源码不提交到 XUI Git。共享 checkout 的实际版本记录在
[`../catalog/reference_manifest.yaml`](../catalog/reference_manifest.yaml)。

## 谁负责什么

- **Supervisor**：核对产品级参考用途、下级调查证据与已有裁决；自身判断涉及实现细节时同样遵循参考优先顺序，按需定向读取或交对应 Role 调查，不代替领域实现和产品终验。
- **Reviewer**：当多个 PM 共用一个仓库或需要全局判断时，提出仓库和 commit 建议；取得明确文档集成授权且 Manifest 在允许路径内时才维护，否则交指定集成者落盘。
- **PM**：围绕本领域的具体问题定向阅读；必要时在本 PM 目录创建 `REFERENCE_NOTES.md`。
- **Worker**：围绕当前实现实际读取适用源码，PM 指定文件作为起点；不足时按 canonical 顺序补查，不把“未指定”或“已有契约”当免读依据，不遍历整个仓库。

这是一套协作说明，不设置 checkout 审批脚本。重点是避免版本漂移和无目的源码阅读。

## 中心节点展示与双内核配置

中心以 **1Panel 的中文多机管理**为主模板。一级“节点”打开所有被管机器，按名、地址或状态找机器，点名称进入同一节点的工作区；节点名和地址在配置、部署和任务回访中持续可见。从任务回原节点，从节点回原筛选清单。高频操作直接可达，详情、说明和日志按需打开。实现使用 XUI 现有前端技术栈，直接采用公开的布局、分区与选择交互；适配或移植的源码保留其许可和署名。后端在负责该数据或动作的领域原生扩充，沿用实际 Node、Task 与已冻结配置。[用户原话](../archive/2026-12-02_USER_UI_REDESIGN.md#用户补充中文参考与原生接口)

1Panel 的节点抽屉按名称或地址定位对象；行操作组件只露出常用动作，其余在「更多」菜单。SSH 公钥页先列清单，新建或编辑才打开带对象名的表单，删除独立确认。XUI 公共中心采用这种列表、抽屉标题/正文/底部操作及确认的层次，保留中心自己的授权判断与凭据安全视图。核对版本为 2026-12-04 的 `283ce138`。[节点选择](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/layout/components/Sidebar/components/node-drawer/index.vue) · [行内及更多动作](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/components/table/TableOperationActions.vue) · [抽屉](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/components/drawer-pro/index.vue) · [凭据清单与编辑入口](https://github.com/1Panel-dev/1Panel/tree/283ce138757092ef1a7688589010d1a45e8dba84/frontend/src/views/host/ssh/ssh/certification)

| 项目 · 2026-12-02 GitHub 星数 | 所查证据与采用范围 |
|---|---|
| 1Panel · 37,571 | 官方中文演示从“主节点”快捷菜单进入“多机概览”，可见节点管理、真实名称、地址和状态。演示只有一台，部分写操作受限。公开选择器实现名称/地址/组搜索、含状态的行、选中后关闭并触发目标变更。XUI 按节点 ID 导航，使用自己的管理状态与已有分组维度。两位用户分别指出多机菜单分散、概览在切换后使用频繁，因此把节点清单提到一级。[官方演示](https://demo.1panel.cn/) · [选择器源码](https://github.com/1Panel-dev/1Panel/blob/a2d00b6a8b69fa5089fe22192101e6eb5339a696/frontend/src/layout/components/Sidebar/components/node-drawer/index.vue) · [菜单分散](https://github.com/1Panel-dev/1Panel/issues/11294) · [频繁回到概览](https://github.com/1Panel-dev/1Panel/issues/11735) |
| 妙妙屋 · 1,211；妙妙屋 X · 117 | 原版官方公开演示当次 502，另起官方 v0.10.1 实际创建管理员、登录，打开节点页，主操作为导入代理链接。X 版的“服务管理”对应远端机器，另有“节点管理”处理代理入口，官方服务页展示“添加服务器”、接入 Agent 和在线/离线。XUI 参考这一对象区分，把首次接入、查看结果、回访既有机器串成自己的唯一流程。X 公开仓库提供安装文件和说明，服务界面依据官方指南实图。[原版节点源码](https://github.com/iluobei/miaomiaowu/blob/c60e03b6f38d00cbadb3b1ebd3a3a4446fe6d1a6/miaomiaowu/src/routes/nodes.index.tsx) · [X 版能力](https://github.com/iluobei/miaomiaowuX/tree/cdfef386f3b2ffd9126f6f695c1c36d8437a325c) · [服务管理实图](https://github.com/mmwx-group/miaomiaowu-docs/blob/ffd2dbc76735d5282a0fd0f560726cf37b182d8b/public/images/screenshots/doc-xray-servers-page.webp) |
| X-Panel · 1,709 | 固定源码以远程服务器 ID 渲染行，每行能发起适用的部署。部署结果与连通检查分别呈现。XUI 将“快速部署”放进目标机器，提交前查看本次实际 JSON，提交后给出原任务与运行修订。此次核查为源码及上游实图。[服务器列表和动作](https://github.com/xeefei/X-Panel/blob/9771142e3331f4fa14bfd0a478dcc4d3e060a49e/web/html/servers.html) |
| 哪吒 · 10,445；Komari · 7,429 | 补查中文监控产品的管理清单和详情。实走 Komari 中文公开面板，十台中八台在线，点“腾讯 上海”进入独立详情后可返回，详情另有 RPC 错误。XUI 节点清单采用自己的累计入/出、当前周期用量、观测时间，未采集明确显示。[哪吒管理页](https://github.com/nezhahq/admin-frontend/blob/a52f13fc919705036111530293120a52252a181d/src/routes/server.tsx) · [Komari 管理清单](https://github.com/komari-monitor/komari-web/blob/d98b5d91c59f6d646ee319ebf97dbb257ef9ae6a/src/pages/admin/servers/NodeTable.tsx) |

Portainer CE 2.45.4 与 Beszel 0.21.2 提供了两台机器实际筛选和返回的对照。Portainer 从 Down 筛选、按名定位进入目标后，浏览器返回保留状态及名称。Beszel 从名称进入独立系统，再回清单。PeerSpot 的 Portainer 总评分为 4.0/5，当次只有一份评审。Beszel 的搜索与分组讨论有 30 个赞。已移植部分分别保留 Zlib / MIT 来源。[筛选入口](https://github.com/portainer/portainer/blob/505380c8eecff08cf513c457494bde91634db9ff/app/react/portainer/HomeView/EnvironmentHeader/EnvironmentHeader.tsx) · [系统清单](https://github.com/henrygd/beszel/blob/c97759f0ca4badc824ab0ff43f1571cc3c8f3a72/internal/site/src/components/systems-table/systems-table.tsx) · [Portainer 评价](https://www.peerspot.com/products/portainer-reviews) · [Beszel 分组](https://github.com/henrygd/beszel/issues/87) · [筛选返回](https://github.com/henrygd/beszel/issues/1858)

3x-ui 的协议、传输、安全和高级设置用于已选节点内部的 Xray 编辑。sing-box 按实际内核和版本提供相应分区。两者部署前均从同一份真实配置进行最终核对。[3x-ui 表单](https://github.com/MHSanaei/3x-ui/blob/267379456ae3bcedbd148d4b158cb72b792ddfc2/frontend/src/pages/inbounds/form/InboundFormModal.tsx) · [S-UI 入站](https://github.com/alireza0/s-ui-frontend/blob/461ec847/src/layouts/modals/Inbound.vue)

## 活动最小集

| ID | 项目 | 用途 |
|---|---|---|
| xray-core | `XTLS/Xray-core` | Xray 协议、字段、默认值、配置校验、Stats/API、运行时和版本语义的权威来源 |
| 3x-ui | `MHSanaei/3x-ui` | 现代 Xray 字段覆盖、配置 round-trip、Client、流量/到期、分享链接和管理 UI |
| remnawave | `remnawave/panel` | 用户明确确认的中心化、多节点 Xray 管理架构参考：Node/Host/Client/Config、状态聚合和 Dashboard |
| x-panel | `xeefei/X-Panel` | 本地出站配置/保存/重启交互，以及域名、Cloudflare 和证书产品流程；已读中转相关源码没有证明双 Node 编排 |
| xray-install | `XTLS/Xray-install` | Xray 版本、安装、升级、systemd、service user 和目录布局 |
| lego | `go-acme/lego` | ACME、DNS Provider、签发、续签、撤销和错误分类 |
| acme-sh | `acmesh-official/acme.sh` | 已选 Node ACME 适配参考：策略持久化、到期续签、安装与 reload；当前交付范围取 PM12，不作为 Controller HTTPS provider |
| reinstall | `bin456789/reinstall` | Debian DD/重装、网络、磁盘、引导和重连恢复 |
| xboard | `cedar2025/Xboard` | 用户指定：跨节点用户流量、节点统计与用户资格分发；不照搬商业套餐或中心 HTTP/WS 拓扑 |
| 1panel | `1Panel-dev/1Panel` | 用户指定：节点选择与配置应用交互；公开网卡监控不是用户额度账本，Pro 多节点实现不得臆测 |

不再为每个 PM 额外分配通用工程仓库。数据库、SSH、React 等常规实现结合当前代码与 XUI 契约，按具体问题实际读取适用官方库源码/示例；不因已有清楚契约免除参考核对。

## 功能映射

| PM | 主要功能 | Reference 提示 |
|---|---|---|
| PM00 | Controller Platform/Task | Remnawave 的中心对象和任务反馈；不采用其通信拓扑 |
| PM01 | Node Platform | Xray-install 的目录、service user 和 systemd；Agent/UDS 为 XUI 自有设计 |
| PM02 | Node/Credential | Remnawave 的 Node/Host 关系；拒绝 Node 主动回连 |
| PM03 | SSH/Bootstrap | Xray-install 的安装结果和目录布局；SSH transport 自行实现 |
| PM04 | Client/Binding | Remnawave 的多节点 Client 关系；3x-ui 的 Client 字段和交互 |
| PM05 | Xray IR/Protocol | Xray-core 为权威；3x-ui 用于字段覆盖查漏 |
| PM06 | Stream/Security/Compiler | Xray-core 的最终语义；3x-ui 的现代字段呈现和 round-trip |
| PM07 | Controller Deployment | 3x-ui 固定源码官方release JSON列表直接移植/完整GPL；Xray-install 的env/download/目录比较；Xray-core 两固定目标配置/进程版本差异，已正常独立亲验；固定源与精确取舍见[#2165](../pm/PM07/workers/normal-core-update.md#reference-与直接依赖) |
| PM08 | Node Core/单配置 Apply | Xray-core 的配置测试、进程/Stats/API；Xray-install 的 service/FHS；单配置结果按 PRODUCT，不恢复旧双 Slot |
| PM09 | Telemetry/Dashboard | Remnawave 的多节点状态聚合；3x-ui 的常用状态与统计展示 |
| PM10 | Traffic/Quota | Xray-core 的 Stats；Xboard 的跨节点用户累计/资格同步；3x-ui 的流量/到期表达；节点 A 须本地执行，不照搬隐藏订阅。Node A 显式 fixed 的实际固定源/采用取舍见下方及 [#2048 唯一合同](../pm/PM10/workers/node-a-auto-cycle.md#reference-实读与采用) |
| PM11 | Relay | X-Panel 固定源码的本地出站 CRUD/template 保存/另行 restart 交互；Xray-core 协议、路由及计数事实。双端编排调用 XUI 原保存/编译/Task/owner，五旧仓储原实现直接移植，取舍见 [唯一任务](../pm/PM11/workers/normal-reality-relay.md#复用来源与必要差异) |
| PM12 | Domain/Certificate | 已选 acme.sh 的 Node ACME 适配；lego 作 ACME/DNS 与文件读写对照；X-Panel 产品流程。Node 自治与 Controller 显式 PEM HTTPS 来源分开 |
| PM13 | System Operations | 无默认外部项目；Debian/Linux行为及实际OpenSSH/x.crypto SSH库为依据。单次命令定向读固定OpenSSH session.c、Debian bash/dash、x.crypto session.go；React cleanup与1Panel明确host/textarea交互仅用于当前System确认，拒PTY/批量/模板/分行trim。实际版本/采用与排除见[#2041 Reference](../pm/PM13/workers/custom-command.md#reference-与取舍)。#2235 定向对照固定与 fresh 1Panel 的单条 `onSubmit`、`CommandService` 和 `loadCommandTree`，采用命名保存和完整文本选择。XUI 显式 Load 调现 `onCommand`，沿原 Node 确认。1Panel 的选择会向 PTY 直接发送。 [#2235 源码与取舍](../pm/PM13/REFERENCE_NOTES.md#2235-system-自存快捷命令) |
| PM14 | DD/Restore | reinstall 的 DD/网络/磁盘/引导；Xray-install 的重装后布局 |
| PM15 | Template/Export | 3x-ui 的链接/导出；Remnawave 的模板/节点/配置关系 |
| PM16 | Web UI | Remnawave 的 Dashboard；3x-ui 的 Xray/Client/Export UI；Xray-core 仅用于字段事实；X-Panel 用于 Relay 出站配置交互与 Certificate 页面流程，不据其本地 restart 推定 XUI 两端应用 |
| PM17 | Draft/Revision | Remnawave 的 Config/Revision 关系；3x-ui 的编辑、Raw JSON 和 round-trip |

每个 PM README 已进一步写明“哪些功能看哪个项目、参考什么、明确不采用什么”。

### VLESS 有序 TCP mask #2230

固定 Xray `5ca6f4b7` 的 TCP loader、反向包裹、Sudoku classic/packed 与 header-custom 握手单元决定本题的两叶组合范围。定向对照 `bb335c6b` 的 manager 接口后，XUI 采用固定版行为，直接复用自己的 PreparedEndpoint、原公开 VLESS 投影、叶校验和 encoder。3x-ui `2730e4d0` 及定向对照 `b54325dc` 供 outbound/stream 结构比较，实际实现沿 XUI 同源显式端点。格式表达和实测连通分别取证。[PM15 来源及固定 Core 证据](../pm/PM15/REFERENCE_NOTES.md#vless-有序-tcp-mask-2230)

### HY2 有序 UDP mask #2228

固定 Xray `5ca6f4b7` 的 UDP loader、manager 和两端 HY2 入口决定反向包裹与标准 Salamander 分组，固定 Sudoku 构造决定末位约束。UDP header-custom 原 matcher 的拦截和透传由双 standalone 实拨及碰撞包迹核对。定向比较 `043d2e47` 的 wrapper 接口和位置规则变化后，产品采用固定版行为，复用 XUI 的叶检查和 encoder。正常原文件消费由 Lichen 和 Garnet 分别验证。[原件与 MPL-2.0 来源](../pm/PM15/REFERENCE_NOTES.md#hy2-有序-udp-mask-组合-2228)

### HY2 mkcp-legacy #2232

固定 Xray `5ca6f4b7` 的 MkcpLegacy/Mask Build、original/AES128GCM、六 header 和 DNS pack 决定 header/value 及构造资格。生产在 XUI 原数组 builder 内增加薄叶并复用同次 PreparedEndpoint、公开 HY2 参数、encoder 和 F09/F07/HTTP/Blob；仅 DNS 字节算法作 MPL-2.0 适配，保精确来源及 256-byte slice 限制。所比 Core `3d3a5041` 的两 Build/DNS 同义，manager API 有差异；3x-ui 固定 `2730e4d0` 与所比 `e535df03` 只作完整结构/form 对照，未复制 GPL 代码或默认值。公开构造接缝、定向生产检查与独立 r3 原 Blob/ZIP/Core 双向分别取证；r2 原失败及固定 Freedom 私有目标规则的测试输入原因保留，PM本次从 `94c4d687` 自构建，在VM23正常SSH/CLI bootstrap/Agent/systemd后显式一次Push，六阶段succeeded/applied及Node/Agent/Core同revision亲核；原applied Blob/同次ZIP第二原文件由固定Core完整双向消费，AES唯一错值失败/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5完整独立预期核对。原九组21对象、SSH/auth及两unit逐项归回，本场八远端/三Controller进程退出、端口释放；VM23已由SUP实际亲核接回，writer=null、稳定SUP保管。完整normal独审及PM最终产品审查已合格；PM负责原PR正常合并与唯一W验收，SUP核PM完整交付并接受PM，实际PR/Role收口状态取原Issue和消息箱。[实际采用与差异](../pm/PM15/REFERENCE_NOTES.md#hy2-mkcp-legacy-2232)

### HY2 单 UDP header-custom #2226

[本题](../pm/PM15/workers/hy2-udp-header-custom-native.md)复用首冻结固定Core `5ca6f4b7` 的UDPItem/HeaderCustomUDP.Build、完整udp/evaluator/state/config、range与真实Hysteria包裹入口阅读及指定fresh `a52db8f6` 定向比较；3x-ui `2730e4d0`/`83ea59fb` 的streamData/tlsData/genHy只作完整native层次对照，不复制GPL代码。采用mode/两单数组/七字段及共享类型/长度/纯uint64事实，保MPL精确来源；metadata matcher反证、standalone透传、采用排除与两个独立normal证明取[PM15记录](../pm/PM15/REFERENCE_NOTES.md#hy2-单-udp-header-custom-2226)。不移动共享pin，不称整个latest同义。

### VLESS单TCP header-custom #2222

[本题](../pm/PM15/workers/vless-tcp-header-custom-native.md)定向读固定Core `5ca6f4b7` 的FinalMask Build/CustomTransform/参数验证、header/custom完整config/tcp/evaluator/state与metadata/错误测试、TCP manager/dial/listen及相关transport消费，比较指定fresh `a52db8f6`；3x-ui固定 `2730e4d0` /指定fresh `83ea59fb` 的streamData/genVless及直接TLS/REALITY单元用于完整native结构对照。生产直接复用XUI四个private helper/encoder，必要Core适配仅类型/长度/纯uint64事实并保MPL精确来源，不引Core依赖或GPL代码。metadata/NAT反证、采用/排除、Worker RAW/TLS与PM独立Ilex WS/TLS的精确证明范围见Task及PM15 Reference Notes，不改共享pin或把定向比较冒整个latest源码相同。

### VLESS单TCP Sudoku #2214

[本题](../pm/PM15/workers/vless-tcp-sudoku-native.md)由PM本人完整定向核固定/fresh Xray FinalMask Build、Sudoku classic/packed/codec/table、TCP/WS和TLS消费单元，以及3x-ui streamData/genVless/server-only filter。采用XUI同次PreparedEndpoint和原VLESS公开投影/private helper，保完整authored mask而不移植外部代码。固定26.7.28语义优先于fresh wrapper/API变化；实际固定/fresh commit、采用/排除和证明边界在Task、PM15 Reference Notes及manifest，不改共享checkout/pin。

### Node A 显式 fixed 的定向来源 #2048

Integrating PM10 实读并核固定源：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/job/periodic_traffic_reset_job.go`、`internal/web/service/traffic_writer.go` 及 web 注册/model 的相关段；Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Services/TrafficResetService.php` 核心事务、`app/Models/User.php` 到期判定、`app/Console/Kernel.php` 调度。采用显式设置、一个串行 writer、cycle 与持久 last/next 同事务及事务后分别记录执行；不采用 central cron、套餐/expiry anchor、系统默认、月历规则、manual 挪 next、inbound/client 重置范围、日志/cache/hook 或额外恢复/放行。本题沿原 Node owner/DB，自行定义已授权 fixed 的原 anchor+秒间隔、最新到期一次处理，Reference 不替用户设置时间。具体行为/原件/hash 与尚未实现/亲验的阶段取 [唯一合同](../pm/PM10/workers/node-a-auto-cycle.md)。

### Client B 显式 fixed 的定向来源 #2050

Integrating PM10 实读同固定 Xboard TrafficResetService、User、Kernel 及补充 ResetTraffic 命令，采用独立 central dispatch、同 DB cycle/last-next 短事务和 per-client 失败继续；due 必须在取得写权后重读，不照抄事务外预筛为防重复。拒绝套餐/banned/expired 过滤、expiry/default/calendar anchor、manual 挪 next、cache/hooks/force-fix。同固定 3x-ui traffic_writer/periodic_reset_job 采用真实 Start/Stop 排空和网络事务外分工，不引入 global queue/Postgres fallback、不重路由 F11/manual/setter、不联清其他 scope 或自动 re-enable。B 只复用 A 的 pure fixed 时间/内容 provider，Node A 生产保持；源/hash/实际读段与取舍取 [唯一 B 合同](../pm/PM10/workers/client-b-auto-cycle.md#必读-provider-与-reference-采用)。

### A/B 显式 UTC 日历的直接移植 #2160

PM10 实际核 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/calendar_renew.go` 全文及真实 periodic job/serialized writer、client 输入持久/查询/reset、inbound autoRenew/reset 和 setting/cron 时区单元。直接移植 `calendarDay`、`daysInMonth` 及 `nextCalendarRenewal` 月候选选择，必要适配为 XUI 明确 UTC anchor 时分秒/纳秒、短月之后仍用原日及有界逆向 LatestDue。GPLv3 来源/固定 commit/修改日期与必要差异保在新 shared 文件及完整 `internal/contracts/trafficpolicy/LICENSE.3x-ui`；不移植全局 GORM/writer、cron、联清、自动 reenable/续期/replay。

Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的完整 TrafficResetService/真实 User-Plan 输入与 save/Kernel-ResetTraffic-UserService、时区来源，以及 Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 reset util/day-week-month task/interval/enqueue/processor 已定向比较且 scoped diff 核净；均不复制代码。Xboard MIT、backend package 声明 AGPL-3.0-only；不采用 expiry/系统默认/Carbon 先规范日、GET 副作用/cache/hooks，也不采用进程时区/Monday/偏移分钟/createdAt/BullMQ/Redis。backend 的版本和读取事实单列，不能写成 panel SHA。完整源码单元、采用差异和证明边界取 [唯一合同](../pm/PM10/workers/calendar-auto-cycle.md#固定-reference-与直接移植)。

## 已有 TLS 域名/证书绑定与客户端消费 #2204

PM12 实际读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/sub/service.go` 完整 resolveInboundAddress/genVlessLink/applyShareTLSParams，并核 latest `c621ba9014a6aa21fd7c9ecf45655e44e24ebf13` 的相同单元：公开连接 authority 与 TLS SNI 分别消费，证书文件不进链接；地址函数未变，相关新增 VLESS encryption/REALITY hybrid 与 TLS cipherSuites 不扩本项目支持范围。Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 HostsEntity/hosts create-update 和 resolveSecurity/resolveFinalServerName/buildResolvedProxyConfig，三文件与 latest `52321390ac4efe04a610811446d87335f1d10a93` 相同；明确 address 与 SNI/配置 Profile 分开。

本题直接复用现 XUI readers、CreateInbound、Patch、Frozen、renderer/exporter；必要适配是同形 typed 公开地址 scalar 与同所选 Frozen 的明确消费，不移植外部代码、地址 fallback、随机/隐式覆盖、Hosts DB、身份或生成体系。3x-ui GPL-3.0、backend AGPL-3.0-only，均未复制代码。完整输入/采用差异与实际函数 diff 原址取 [#2204 Task](../pm/PM12/workers/hostname-binding.md#首接缝与-reference-复用) 和 manifest 本题条目，不改公共 checkout/pin 或用外部来源替换核心合同。

## 什么时候拉源码

先实际读适用源码；可以在线读取固定版本，也可以使用已核对的本地副本，不强制为每次读取 clone。需要本地定位或验证时再拉取，例如：

- 官方文档没有给出字段默认值或组合限制；
- 面板行为需要核对真实对象关系或页面流程；
- 安装、ACME、DD 等专项行为必须确认脚本或库的真实实现；
- 多个 PM 对同一个外部行为理解不一致。

本地没有缓存不等于没有参考；已有契约只限定选择范围，不免除实际阅读。参考冲突、无适用参考或查后仍不能决定时，按用户要求沿 Role 链给出证据与具体选择。

## 建议操作

```bash
mkdir -p reference_projects

git clone --filter=blob:none --no-checkout \
  https://github.com/<owner>/<repo>.git \
  reference_projects/<owner>__<repo>

git -C reference_projects/<owner>__<repo> checkout --detach <commit-sha>
```

研究记录保持简短：

```text
Repository / commit:
研究问题和关联 Function IDs:
查看文件:
观察到的行为:
XUI 采用:
XUI 不采用:
许可证/是否复制代码:
```

`XTLS/Xray-core` 始终高于面板实现。`remnawave/panel` 的全项目中心化管理参考地位不得再次遗漏或缩窄。

## 2026-09-12 用户指定研究

- [Xboard 源码研究](REFERENCE_2026-09-12_XBOARD.md)：固定 commit 的用户总额度、节点额度、流量上报、可用用户同步、重置与离线边界。
- [1Panel 源码研究](REFERENCE_2026-09-12_1PANEL.md)：固定发布版的节点选择、配置文件检查/应用及公开源码边界。
- 上述报告保留当次实际源码证据；后续实现按现行参考顺序核对，不把历史报告当作本次已读源码，也不以名称或功能宣传代替源码。
