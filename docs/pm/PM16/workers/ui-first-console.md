# 中文中心控制台与节点试用

唯一产品分支 `codex/pm16-ui-first-console`，原基线 `9347cda7`，启动集成 #2267 `e5c840d1`，依用户后续裁决实际集成 #2270 `1be81d4672b60fc6f435486624df76d46d7bbe42`。直属 PM `PM16-ui-first-console`，唯一 Worker `WORKER-PM16-2268` 使用 `gpt-6.2-sol/max` 和独立 detached `/work/xui/.worktrees/w16-ui-first-console-2268`。普通 UI 接入与现有 provider 稳定，使用默认配置。 [#5 原指派](https://github.com/wcyws/xui/issues/5#issuecomment-7120820726) · [#2268](https://github.com/wcyws/xui/issues/2268) · [#1403 置顶](https://github.com/wcyws/xui/issues/1403#issuecomment-7078528122)

## 用户操作与来源

管理员从固定 `linux/amd64` Docker 发行的一条安装命令启动空库，此后在中文中心界面自行完成试用。先保存 SSH 凭据和节点，从同一节点显式测试 SSH，按需确认变化的主机密钥及初始化。设置节点额度 A 和计量方式；用普通表单准备 Xray 内核与常用业务入站，从“客户端”保存全局身份、同节点入站绑定和客户端额度 B。把草稿保存到中心，再从“部署应用”明确下发同一节点。打开 HTTP 202 原任务及日志，核对完整任务号、Task 修订与同一节点独立采集时的确认及运行修订。随后从“运行总览”的原 #2056 选择此已应用入站、已绑定身份、中心可达的业务地址与相应 TLS 字段，显式保存选择、手动检查并查结果、原因、时间、任务及来源修订。成功指中心实际用固定 Xray 经该连接获取固定 HTTPS 目标 HTTP 204。个人电脑运行下载文件为可选体验。11 个既有入口共享导航、表单层次和响应式样式，保留原任务、错误、业务功能与高级草稿编辑。 [原节点确认](push-node-confirmation.md) · [原代理检查](../../PM09/workers/node-health-probe.md#最小生产合同)

按[唯一启动](../../../README.md)读完整适用规则、本合同和 #5/#1403。PROD 取 [产品定义、中心运行、P0、身份、保存与应用、两层额度](../../../core/PRODUCT.md#产品定义) 和 [Node 修改合同](../../../core/PRODUCT.md#node-修改合同)；架构取 [总体框架与 Controller runtime](../../../core/ARCHITECTURE.md#总体框架) 与 [依赖方向](../../../core/ARCHITECTURE.md#依赖方向)。本任读 [C29-F02](../../../catalog/FUNCTION_CONTRACTS.md#c29-f02--nodespage)、[C29-F04](../../../catalog/FUNCTION_CONTRACTS.md#c29-f04--nodexrayeditornodeid)、[WEB 节点接入](../WEB.md#node-onboarding)、[Typed Draft](draft-workspace-ui.md#完整消费行为) 及 GitHub/WORKFLOW 当前操作小节。后续接到相应页面前读 C29-F01/F08/F10/F17 与实际依赖完整合同。PM 持有领域正文、独立验收与唯一 PR 的写权。Worker 在原 Issue 交证据并向直属 PM 报告。

## 远端多节点首屏与双内核

从空中心只显示管理员已保存的节点。同一宿主可独立承担中心和节点角色，经同一 SSH/Agent 接入，不因部署中心自动加入节点。最近产品要求及多参考分工以 [#2270](https://github.com/wcyws/xui/pull/2270) 和 [原产品 PR 最新裁决](https://github.com/wcyws/xui/pull/2269#issuecomment-7121203356) 为准。#5 中间的 Remnawave 单参考指定已被允许多来源的裁决更新。

- 节点首屏桌面用 Komari 的紧凑表格，窄屏用逐节点卡片。取 Remnawave 的状态、节点标识和行操作并列结构；逐台进入管理、同节点 Xray 配置、下发与观察。下面的固定 3x-ui 适配是已完成的抽屉、首屏旧材料和 Xray 表单来源。新计量列和管理组织按上述分工。节点详情已有可展开数据和 Statistics 历史入口，哪吒用于详情趋势组织的后续参考。有实际适用数据才配置图表。
- 在同一节点行或卡直接显示“累计入流量”“累计出流量”“本周期用量”和节点计数原 UTC 时刻。使用现有 `getNodeDetail(id)`（`GET /api/v1/nodes/{id}`）、`SavedObservation.traffic.value.node.{inbound_total,outbound_total,cycle_usage,updated_at}` 及 `received_at`。保持精确字节数，中心收到时间另有含义。管理状态仍取原 DTO。无中心观察、缺计数、流量段失败、详情读取失败、旧观察、真实零按各自实际内容显示。显示时刻和历史/过时文本，保留原值；可用默认 30 秒采集据以给出超过 90 秒的接收提示，作为显示提示，不作为状态、额度或管理 gate。保来源版本与节点 ID，缺、错或迟返不能覆盖另一节点；列表加载/同页刷新只读中心，沿既有节奏和普通刷新。通过同一节点详情的原观察读回，系统网卡速率另有来源。
- 同一节点 Xray 页面继续保留其 Node ID、现有型别与真实版本、普通/高级字段、显式 Save/Compile 路径。进入部署保留明确同一节点（可使用精确 ID 查询入口及原成功列表过滤）。下发结果继续经原 Task 跳转同节点独立观察。节点页面不得从已建节点或保存草稿推定内核已运行，运行版本/确认依已保存观察。
- 运行支持目前为 Xray。页面清楚告知 sing-box 运行尚不可用，实际官方配置、校验、Node apply、修订及端到端证据另由 Supervisor 管理 [#2271](https://github.com/wcyws/xui/issues/2271)。后续 sing-box UI 适用 S-UI 的入站、出站、DNS 和规则结构，字段以该内核固定版为准；本任不增加可选假入口、数据或后端。 [参考源码及版本](../../../core/REFERENCES.md#中心节点展示与双内核配置)

## 本任可运行结果

- 公共壳继承原路由和原 provider；桌面侧栏及移动抽屉统一提供 11 个原入口、当前页状态与键盘可操作的打开、关闭、导航。沿 3x-ui 节点信息层次，把真实持久节点列表、可用行操作及清楚主动作置前。节点状态采用原 `/api/v1/dashboard/nodes` 的 `node_id` 与 management DTO，保留其来源、时间、未知及失败语义；可沿现列表重读，无新增后台轮询。节点清单、状态读取与节点应用各有自己的来源。
- 节点接入用清楚的弹窗或聚焦表单承接 `NodeOnboarding` 的持久凭据和节点对象。新增凭据可在接入过程中完成；已有安全凭据选择、添加回包、列表重读、同一目标测试和初始化可连续操作。通过原 `restApiClient` 消费 credentials/nodes、原 exact-ID SSH test、变化确认、bootstrap 和原 Task 读回。节点写前的 source/pending guards、编辑与安全删除及取消、Clone、当次管理收据、独立额度和原 `?detail=` / `?quota=` 深链继续可达。不变更 SSH 自动首次信任、已有信任变更确认或先验证后初始化的规则。无表单打开/导航触发的写入。
- Xray 首次配置把原 `core_type`、`target_version`、`api_address` 接到普通表单。空库 `EmptyDocument` 三值为空；用户明确填目标 Xray 版本和已设置的回环 API 地址。只在本地更新现 `DraftEditor` 的 `core` 分组，后端 PATCH 以整组替换，提交三字段。用户仍显式“保存草稿”，沿原 `GET/PATCH /api/v1/nodes/{id}/draft`、同库空草稿 GetOrCreate/PatchService、正常已保存 Compile。已有 Draft 值、目标/来源变更、原错误与未保存内容沿编辑器规则处理，普通表单与高级 JSON 共用同一草稿，不写入身份、入站授权或 raw patch，不自动安装或应用。原入站新增及 Basic 普通表单直接复用。本任从节点接入首屏有明确入口进入同一节点 Xray，既有独立版本安装控件继续可用。
- 第一段的固定 3x-ui 来源为 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`。直接适配 `frontend/src/layouts/AppSidebar.{tsx,css}` 的侧栏、活动路由和左侧抽屉核心交互，`frontend/src/pages/nodes/NodesPage.tsx` 的首屏操作和展示次序、`NodeList.{tsx,css}` 的工具条、行/窄屏卡片与分组动作、`NodeFormModal.{tsx,css}` 的聚焦字段和保存/取消结构。对比上游 `3f7e77e6f8a5bcd89f119d22c228e32b31402118`，侧栏改用集中路由，节点页增加节点面板能力，列表调整状态文本、格式和其他展示，表单增 tag 渲染。固定版已有本题需要的布局和交互。XUI 保留 React Router、原状态、现有 CSS 和原 API；3x-ui 的节点运行身份、API token、mTLS、transitive 子节点、远程面板更新、批量操作、路由与依赖不移植。记录最终直接采用的代码段、XUI 差异和 GPL-3.0 许可。 [固定节点源码](https://github.com/MHSanaei/3x-ui/tree/2730e4d071ae7d05225d44930463fccfa89b630e/frontend/src/pages/nodes) · [固定导航源码](https://github.com/MHSanaei/3x-ui/tree/2730e4d071ae7d05225d44930463fccfa89b630e/frontend/src/layouts)

Worker 本任 tracked 路径如下。测试输入、截图、日志放 assigned `.local/`，用原项目生产构建，材料覆盖变动路径。

```text
web/src/AppShell.tsx
web/src/styles.css
web/src/pages/NodesPage.tsx
web/src/pages/XrayPage.tsx
web/src/pages/DeploymentsPage.tsx
web/src/features/nodes/NodeOnboarding.tsx
web/src/features/nodes/NodeList.tsx
web/src/features/nodes/NodeFormModal.tsx
web/src/features/xray/CoreSettingsForm.tsx
web/src/LICENSE.3x-ui
web/tests/NodesPage.component.test.mjs
web/tests/XrayPage.component.test.mjs
web/tests/DeploymentsPage.component.test.mjs
web/tests/ui-first-console.browser.mjs
```

## 证据与区间

Worker 交可复跑命令和 exact commit。使用生产入口及 fresh 本地 DB/正常 REST 证明桌面和窄屏公共壳、真实列表、凭据与节点回读、显式管理入口、表单保存与重开后同一 Draft 版本。用现有入站编辑器配置一个明确的常用入站并核正常编译所见内核版本、回环 API 和业务监听。准备过程使用自己的测试输入；如只用独立 Controller 产生第一片证据，SSH、初始化、应用和代理检查列为后续真实来宾验证。真实接通后即向 PM 报 `checkpoint`，继续整理可执行材料，到本任结果和证据可交清时评估续任或同岗接续。不在本任面上展开后续页面实现。新增后端、产品行为或实际验证扩张、未授权删除、与参考或接口差异、反复返修或上下文负担触发提前复核。需要接续时沿同一任务、同一执行权和 DELIVERY 处理。

Worker 新版另证真实已保存观察接线，验证无观察、读错、段失败、不同节点、旧样本和真零。PM 读固定源码与完整 diff，亲自用独立于 Worker 的凭据、节点、草稿和新库，通过正常浏览器确认首屏、同节点和原保存/编译边界。新增公开首屏用实际远端节点的原始读数逐项比对，并用另一空节点核来源隔离。交 SUPERVISOR 原 #5 及 mailbox checkpoint。验收材料的网络及独立环境准备归 PM。最终证据从新固定包、独立中心/节点来宾及真实原件取得，覆盖上述用户操作、原 Task 与节点修订、中心代理检查和关键屏两种尺寸。分别记录真实固定目标可达性、失败原因与证明局限。NAS、gateway、VM23、#2250、原演示、已归档角色及资源不用于本任务。遵循[最新用户范围](../../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。

所有 Git 和 wrapper 经环境带 `gc.auto=0`、`maintenance.auto=false`，fetch 用 `--no-auto-maintenance`。Worker 在本树提交，PM 在唯一产品分支集成。Worker `status/checkpoint/delivered` 与续任按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 发给直接 PM。能力全部验收、固定发行、产品合并与子链收口后才由 PM 最终 `delivered`。

## 同一产品的运行覆盖

| 管理员动作 | 已有 Xray 入口 | sing-box 当前依赖 |
|---|---|---|
| 新加节点、凭据、测试 SSH、系统运维与已保存硬件观察 | 节点工作区、系统维护、运行总览；共享 Node、SSH 与 Task | 共用 Node 与 SSH；内核初始化、服务和健康待真 provider |
| 版本与配置、校验、发布 | Xray 目标版本、现有版本安装和普通/高级配置、编译、部署应用 | 目标版本、原生入站/出站/DNS/规则、官方校验和应用待 #2271 |
| 运行和诊断 | 原 Task 日志、节点观测和本次修订；运行总览原真实代理检查 | 运行修订、日志/版本及真实代理回执待 #2271 |
| 流量、身份及导出 | 每节点计量/Node A、全局身份及各节点 Binding、额度 B、统计、现有导出 | 计量与适用身份/额度语义及导出来源随 #2271 核清 |

## 固定发行与独立验收

安装资产 `785657606` 实际从 GitHub 下载，SHA256 `03a6b3a397aeadcd9ac87891d5b008e8a3f478c203ed1a2b05abcb22bbe1b980`。对应源码由 `394be2dd7d07b4902311a2410005b464a3bcb1f8` 归档，源码资产 `785657609`、SHA256 `a26796e0126e6de8b4f4e632d533115a9694ecff59a76771da34ad26cd5e6b64`。在对应源码上以固定 Node 22.23.3、Go 1.25.14 运行仓库的生产构建。Docker 装配沿固定 Debian 运行层、固定 Go 基底 CA 和原发布校验通过的 Xray 26.7.28，镜像 ID `sha256:6f26a96a2e572325449b0414ff915cba9321aaf18131a53c8ac93a58e45cc74d`。安装后校验实际运行镜像、嵌入 SPA 与许可文件字节。 [安装及宿主](../../PM00/CONTROLLER_DEPLOYMENT.md#一键部署并在中文中心完成节点试用-2269) · [发行及对应源码](https://github.com/wcyws/xui/releases/tag/controller-2269-zh.1)

PM 亲验两台新的 Debian 12.15 amd64 来宾，中心 Docker 20.10.24 overlay2，确认中心库与 SSH 凭据清单起始皆空。这次用不同前次试验的节点、SSH 密钥、身份与配额。

| 正常浏览器操作 | 原响应与结果 |
|---|---|
| 接入新节点、SSH、初始化 | 四项测试通过，首次信任与独立来宾的 ECDSA 主机指纹一致。初始化 Task `2b18dcdaf4e18cbf6fd5501c7e11b2d2`，`succeeded/completed`，节点实际 Xray 26.7.28。 |
| 保存身份和配置 | 使用普通表单建立 Freedom 出站及 VLESS RAW 入站，Save 与 Compile 读取明确输入。保存 8 GiB A、4 GiB B、同节点和入站绑定。 |
| 显式下发和独立回读 | 原 Push `0e43b8c8578404b32f03af655bda9848`，`succeeded/applied`。节点 `6dc92203c67b01cf30615e940d3852be` 在 `2026-11-24T04:20:26.497332079Z` 确认原修订 `83d6ce30c11971226cd347d3fea3ce67`。 |
| 中心真实代理和原任务 | 手动 Task `320c0d1d9d24137779a832c00d69b3d3` 为 `succeeded/completed`。运行总览对同节点、`inbound-1`、`pm16-qingya-2269`、同已应用修订显示 `success/http_204`，观测时间 `2026-11-24T04:20:44.631986954Z`。在「任务记录」用原 ID 打开终态和两条 SSE 日志。该次保存设置后立刻操作时卡片未保留原 Task 链接，公共任务入口可恢复全详情。浏览器写入记录仅一次 Push 和一次手动探测。 |
| 节点显示与全站导航 | 在 1365px 和 390px 各打开原 11 个入口，核活跃导航、简体中文标题、页面宽度及同节点配置到部署选择。节点清单显示与原响应一致的 `4000 B / 11628 B / 15628 B` 和 `2026-11-24T04:22:49.93709932Z`，读回期间无额外写入。「导出」可进入原客户端订阅或节点草稿入口。 |

本场网络将固定目标解析到保留地址 `198.18.0.13`。通过正常草稿的现有 Freedom 规则，仅为独立试验节点允许这一地址的 TCP 443。标准 HTTPS 验证、固定目标和 Xray 默认设置依原 #2056，产品运行条件详见发行说明。此前候选原失败 Task `3a64b6a5009428b5276d1dcbd50a55e2` 及原修订保全；它与真实计量首屏的检查点独立。此包实测一个 VLESS RAW 测试入站、中心和独立节点之间的隔离链；独立外部客户端、公网部署和其他协议尚无本场实测。 [失败因果与首个 204](https://github.com/wcyws/xui/issues/5#issuecomment-7121755847) · [固定包资产](https://github.com/wcyws/xui/releases/tag/controller-2269-zh.1)
