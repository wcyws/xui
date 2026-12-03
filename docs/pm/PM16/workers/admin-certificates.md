# 按域名办理所选节点的证书并回访本次任务

直属 PM16-2342 的唯一 W16-2364，任务 [#2364](https://github.com/wcyws/xui/issues/2364)，上级 [#2342](https://github.com/wcyws/xui/issues/2342)，负责 C29-F12 原生证书工作区。基线 2f2b1ff1，PM 使用 codex/pm16-admin-workspace-2342，Worker 在 /work/xui/.worktrees/w16-admin-certificates-2364 以本合同提交的 detached HEAD 实现。PM 独验后管理唯一产品 PR。工具 /work/xui/tools/role-mailbox/role-mailbox，库 /work/xui/.local/role-mailbox/state.sqlite3。

管理员在公共证书清单辨认节点、搜索域名、选已保存的配置；对象详情持续显示所选机器、域名和配置，显式签发或强制续签。受理后保留最初返回的 Task ID，经链接打开该次任务与持久日志，重开仍是原 Task。另读同机状态，按所选 profile 对照原策略、安装、操作结果与原时间，处理读失败、无对应记录、不同配置和切换场景，避免把节点整体获取时间当作操作时间。原有保存设置、DNS 管理、TLS 绑定、读取与原兼容能力仍可办理。一次仅展开相关操作，桌面与手机共用中文任务层次。中心保存与受理、节点持钥/执行、实际结果分别依原来源。

读 docs/README.md 唯一链、12-02 原话、PRODUCT 的多节点/证书/Task 及 docs/pm/PM12/workers/node-certificate-autonomy.md 的动作、读侧和已验边界，以及原 DNS、绑定合同的直接调用处。1Panel 本地 /work/xui/reference_projects/1panel-20260912 的 e7ef3574 frontend/src/views/website/ssl/index.vue 使用 req.domain、TableSearch、Detail 和行 apply/log；移植其清单搜索与选定行操作，适配本项目原 React 和 API，保归属。原 CertificatesManager 拉节点/域名/配置，issueCertificate/renewCertificate(node, profile) 返回 TaskRecord，/tasks?task_id= 读真实详情日志；getCertificateStatus(node) 的 installations 与 autonomy.profiles 按 profile_id 对应，分别有记录时间。保留 DNSRecordsManager、HostnameBindingEditor、各既有写入前提和防迟到处理。全站运维与中心恢复另沿原入口。

允许 web/src 内证书界面及其必要直接路由/已有 API 成员/样式、受影响的直接测试、本文件及本段画面。其他领域原生接线确有缺口先举证给 PM 协调。Worker 独立新库和项目自有测试输入，正常 production SPA，两个可辨节点/域名/配置。1440、390px 从办理到原 Task/日志按首次 POST ID 及真实独立事实核对，留可复跑命令、实图、原输入与精确结果（含失败或无记录）。不读 PM 独立输入、受限原件，不使用现场或外部 DNS/ACME 写。#2127 旧成功与本次新路径分别陈述。首次真实集成向 PM 报 checkpoint。固定实现、材料和精确未验/接续交回直属 PM；其独验合并和 STATUS 还权，最终安装发行归 #2357。区间限本结果，身份/资料授权变化、现场或上下文承压沿原链报告。已核清有界 UI 工作，默认 Sol 6.2 max。无获准债。

## 实际接线

从「证书管理」进入已保存配置清单，按域名搜索或按节点筛选。选定一行后，域名、节点名称及 SSH 地址、配置名称和中心保存时间始终在当前详情。返回清单保留两项筛选。签发和强制续签沿原 POST，返回的首次 ID 进入 `/tasks?task_id=…` 原详情和持久日志。手动读取原任务时单列任务状态、办理结果及阶段，未知与跳过取既有安全回执。开始下一次提交时清当前回执，旧链接保持可用。

「节点证书状态」走原节点 GET。选定配置只显示相同 `profile_id` 的安装和自治记录，保留节点收到策略、最近安装、操作开始／结束、中心读取、接收及节点采样的各自时间。读失败和成功读取后无匹配记录分别呈现。清单菜单内可以独立打开原节点级读侧、服务商、主机名、DNS 记录与 TLS 绑定，新建配置从清单直接进入。DNS 和 TLS 绑定继续复用原组件与实际 POST pending。

直接移植 1Panel `e7ef3574` 的 `TableSearch`/`req.domain` 绑定、证书表格域名列、所选行 Detail 与 apply/log 入口顺序。核过上游 `b6b40ab6` 仍有对应搜索和行操作，搜索改为独立 `searchByDomain`。XUI 使用已有的保存清单作本地匹配，Profile → Hostname/Node 按原 ID。View 以 React 对应清单和行详情，操作使用 XUI 已有受理 ID 及 Node 持钥流程。参考项目独有的上传、私钥页面及批量操作在其自己的面板体系。 [1Panel 证书清单](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/website/ssl/index.vue) · [搜索控件](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/components/table/TableSearch.vue) · [采用声明](../../../../web/src/features/certificates/CertificatesManager.tsx) · [GPL-3.0](../../../../web/src/LICENSE.1panel)

## Worker 验据

固定产品 `e7c846461c560b3d30664540ea44ff37651f8418`，embedded Controller SHA256 `c097a472a2c35702f49d081a7b4151496c12ae69109ec94378d47761c695d9eb`。证书界面使用项目自有 `.invalid` 域名、两个本地 OpenSSH 与真实 Node Agent、全新中心库和钥匙。Agent 分别处于只有 loopback 的网络命名空间。中心按原 API 预存测试对象，浏览器点击发起真实任务。原 Task 九字段、两个 `task.runner` 日志及其顺序和时间，与独立中心 SQLite、首次 POST、直接 GET、SSE 和同库换进程／换浏览器读回比较。每宽一次证书 POST，回访和状态读取纯读。

| 视口 | 所选目标与首次受理 ID | 节点独立读回 | 实图 |
| --- | --- | --- | --- |
| 1440 × 960 | 榛木东区、`edge-alder.w16.invalid`、东区证书；签发 POST202 `381ba7d37cc4ea5fdfc2f4fe2a0f1a9f` | 原 Task 失败，`certificate.acme_failed`、ACME 退出 1。读到事先通过本地真实 installer 安装的 PEM 和独立安装时间。切至同机同域名的东区备用配置后，安装、策略和操作显示无对应记录。 | [清单](assets/admin-certificates/worker/1440-certificate-list.png) · [办理回执](assets/admin-certificates/worker/1440-terminal-receipt.png) · [节点读回](assets/admin-certificates/worker/1440-matched-status.png) · [备用配置](assets/admin-certificates/worker/1440-alternate-status.png) |
| 390 × 900 | 白桦西区、`ship-birch.w16.invalid`、西区证书；强制续签 POST202 `65d456ada84bc73ce49afd4dba638550` | 通用 Task 成功，本次续签已跳过，`acme_not_due`、ACME 退出 2。节点保留此前收到的策略，实际安装为空。停止该测试 Agent 后重新读取，正常给出 `certificate_observation.unavailable`，旧操作时间和成功空读回消失。 | [清单](assets/admin-certificates/worker/390-certificate-list.png) · [办理回执](assets/admin-certificates/worker/390-terminal-receipt.png) · [节点读回](assets/admin-certificates/worker/390-matched-status.png) · [读取失败](assets/admin-certificates/worker/390-read-failure-status.png) |

Worker 自有材料位于此工作树 `.local/admin-certificates-2364/README.md`。`fixed-two-widths/evidence/verified.json` 保留两宽的节点、配置、原 Task、原时间与结果。`replay-01` 用新库和两台新本地目标全程复跑，退出 0。桌面新 Task `daef3ae4a1f978189b7fee72aebf1009`，手机新 Task `cb1e28eeb2df665608daaa851e886156`，同库重开仍各得两条原日志。其 `evidence` 保留原请求、回包、DOM 和独立 SQLite/IPC 比对。 [桌面重开日志](assets/admin-certificates/worker/1440-reopen-original-logs.png) · [手机重开日志](assets/admin-certificates/worker/390-reopen-original-logs.png)首次真实移动集成已沿消息箱报告 `6725`，当时测试期望为失败而实际续签跳过，原 `proof-mobile/evidence` 保留。生产构建、原 DNS/绑定/Task 页面组件测试，以及真实 Controller 证书保存／重开测试通过。公共 DNS/ACME 成功签发、自然到期和节点生产运行沿 [#2127 独验](../../PM12/workers/node-certificate-autonomy.md#pm-独立亲验与剩余边界) 的原固定版本追溯，本次证明局部 UI 新路径。

## 本任交回

本任从指定 detached 基线完成 #2364。两宽继续使用同一产品、任务入口和本人测试状态，精确读回后到界。固定 detached 产品与画面、复跑材料交 PM16-2342，接续由其在独立输入和库上确认最终产品、整合和判断验收。Worker 本地 Controller、OpenSSH、Agent 均由测试脚本在结束时关闭。全站由用户用同一默认 Compose YAML 在绿联空项目启动并从另一台 LAN 浏览器实际办理；应用、代理等完整链路及安装发行分别沿 [#2341](https://github.com/wcyws/xui/issues/2341) 和 [#2357](https://github.com/wcyws/xui/issues/2357) 收口。
