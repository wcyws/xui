# 从公共用户清单导出指定节点上的订阅

[C29-F08 / C29-F15 · #2354](https://github.com/wcyws/xui/issues/2354) 归 [PM16 公共管理界面 #2342](https://github.com/wcyws/xui/issues/2342)。整站交付从单 YAML 在 NAS 启动，管理员在浏览器完成日常操作。本片从一级「用户」找指定真实身份，选择该身份在指定机器上的绑定、保存及重读、取得该绑定的订阅。桌面及 390px 手机都能认清当前对象、来源、实际文件与中心保存结果。余页和单 YAML 由原主管统筹。

## 行为和复用

直接复用 [1Panel 主模板已移植的对象查找与确认](admin-node-onboarding.md)、本库 ad5aa9ed 的 ClientsPage 和 BindingEditor。清单可按 ID、显示名或邮箱定位；节点用真实名称/地址及标识识别。选中后以当前身份与机器组织操作，保存只在明确请求时执行。常用绑定和导出可直达，身份管理、额度和进阶诊断按需可达。保留原入口、兼容数据、既有权限和错误。切换后只呈现新对象的绑定和下载。实际复用来源和适配由实现者记入本页。

持久 GlobalClient 六字段、节点目录、DraftView.node_clients 的匹配键、完整及局部保存遵守[用户与节点绑定合同](../../PM04/workers/client-binding-workspace.md)及[现有绑定局部保存](../../PM04/workers/node-client-binding-patch.md)。Client B 为全局独立额度，节点 A 归节点；编辑、中心保存、显式下发各有实际效果。沿 [PRODUCT](../../../core/PRODUCT.md) 的身份、中心保存及两层流量章节和 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架与依赖方向。先读既有 Web 及获得的服务合同。

原 SubscriptionExportDialog 只用已持久绑定的入站、所选来源与真实返回的 artifact；沿用[静态导出](../../PM15/workers/static-links.md)的默认 applied、显式 saved_draft、原权限/可用性、限制、显式地址或已绑域名、一次预览及同份内容下载。保留集合、已有格式和旧 /export 指路。界面层无需另造用户、列表源、订阅服务、缓存或推送。必要域外改动先带路径/调用依据交直属 PM。业务删除按用户现行要求。

## 分工与验证

PM16-2342 单写本岗 README、唯一产品分支 codex/pm16-user-subscription-2354 及 PR。W16-2354 仅在 /work/xui/.worktrees/w16-user-subscription-2354 detached 冻结本合同提交工作。允许 web/src/pages/ClientsPage.tsx、公共导出指路所在 PlaceholderPage.tsx、web/src/features/clients 与 features/export 的直接成员、公共用户/关联导出的路由成员与 styles.css 对应规则、web/src/api 中对应既有方法及直接测试、本任务文件。可在 Worker 自有项目临时根开发并交付必要的可运行浏览器证明，材料可引用，包含支持 PM 自定两组输入的新库准备及正常浏览器步骤。禁止使用受限旧资料、其他岗位 DB/key 或现场；独立新库。恢复、SSH、发行不在本片。

Worker 在真实 Controller 首次跑通选择和导出后向 PM 报关键发现；交固定提交、命令、依赖、两组不同身份/节点数据的实际运行与桌面、390px 画面。PM 在固定候选使用自己的数据亲跑公共导航、定位、选择、保存并重开、下载实际文件，检查标识、节点入站、来源/额度和解码的身份、地址等字段与独立预期；以实际文件保全及必要脱敏画面为据。新库可采用正常保存草稿来源，无应用时保持原 applied 结果。原用户数据、路由和已交节点页保留。无批准欠债。Worker 到界交付直属 PM；目标错配、跨域写入或材料/判断承压，先报告 PM 复核。

[统一通信](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告) 使用 /work/xui/tools/role-mailbox/role-mailbox 及项目自有 DB。首次核验后报 status。选 gpt-6.2-sol/max 默认 Worker 配置，工作为已冻结 UI 实现与真实消费。运行入口为 /work/xui/.local/pm16-admin-2342/subscription/worker-result.json，仅含创建元数据，现场材料按各自目录保管。

## 实际复用与适配

- 公共导航继续进入 `/clients`。本库 `ad5aa9ed` 中 `web/src/features/nodes/NodePicker.tsx` 已移植 1Panel 选择器的关键词匹配与选择后确认。用户清单直接适配该段匹配逻辑，按已保存 ID、名称和邮箱查找，以行内操作读取确切身份，节点选择显示真实名称、管理地址与 ID。1Panel 固定 `a2d00b6a8b69fa5089fe22192101e6eb5339a696` 及当次公开分支 `5837f1799d96159f14c816e2c021b1d118115332` 均核读同一 `node-drawer/index.vue`，查找、确认目标和关闭选择的行为一致。用户清单采用单一列表，用户关系与界面状态直接使用 XUI 的数据，1Panel 收藏、分组和权限分支不适用。许可沿已有 `web/src/LICENSE.1panel`。[固定源码](https://github.com/1Panel-dev/1Panel/blob/a2d00b6a8b69fa5089fe22192101e6eb5339a696/frontend/src/layout/components/Sidebar/components/node-drawer/index.vue)
- 原 `ClientsPage` 和 `BindingEditor` 继续执行真实列表、精确身份读取、已保存节点目录、`DraftView.node_clients` 匹配、完整保存及分字段 PATCH。中心回执展示入站和启用状态，重开时读取持久绑定。身份创建、按 ID 读取、编辑、删除与流量观察可按需展开。原编译、部署及解除绑定入口继续可达。公共「导出」页仍指向该用户页。
- 原 `SubscriptionExportDialog` 继续从已保存绑定取入站 ID，使用默认 applied 或显式 saved_draft、手填地址或所选来源的域名绑定。预览直接使用原 API 返回的来源、运行状态、配额、原因与 artifact。下载使用同一次预览的文件；切换用户、节点或来源会使旧预览失效。原 raw、Base64、Xray 客户端 JSON 与批量 ZIP 可用，协议、权限和资格仍由原服务判断。

## Worker 验证与 PM 接续

真实生产 Controller 嵌入 SPA，走公共「用户」入口。1280px 的杉木用户、北区节点保存并重开后实际下载 raw；390px 的枫叶用户、南区节点执行同一流程，实际下载 Base64。两笔分别核对独立的身份 UUID 与统计标识、节点和绑定入站、独立 A/B 额度、保存时及进程重开后的值、文件名和外部端点。默认 applied 显示尚无已应用版本，下载不可用；显式 saved_draft 取版本 2。下载逐字节等于同一次预览的原 artifact，解码指向选中用户和外部地址；切换后清除旧预览。390px 实测从公共菜单进入和原「导出」页返回用户清单。两套端点为本次独立测试输入，真实代理连接与节点运行确认留在原归属。

复跑材料取 `/work/xui/.worktrees/w16-user-subscription-2354/.local/subscription-2354/README.md`。该目录保留初次集成原件，以及 `fixed-01/sample/downloads.json` 所索引的两组真实下载、请求/响应、中心重开回读与桌面、390px 脱敏画面。独验可在 PM 产品树构建自己的候选 Controller，另写两组已知身份、节点和对外地址，以新目录、新 DB/key 复跑。下一接续点为 PM16-2342 核 Worker 固定提交并在唯一 PR #2355 用自选输入验收。

## PM 独立验收

PM 在实现提交 `886a2f89` 重新构建生产嵌入 SPA 的 Controller，以独立 DB/key 重新打开既有两组中心记录。两笔均从首页的公共「用户」进入。1440px 按名称定位林溪，390px 打开手机菜单、按邮箱定位江澜。分别选中北仓和南湾，核显示的用户、节点 ID、绑定入站和用户额度 B。两组都实际保存停用、刷新并重新选择后读到停用，再保存启用、重开读回。保存响应中的 client_id、node_id、inbound_ids 和 enabled 与独立输入逐项一致。

| 视口及用户 | 指定节点 / 持久入站 | 文件中实际对外端点 | 下载文件 SHA-256 |
|---|---|---|---|
| 1440 · 林溪 | 北仓 / cedar-entry | cedar.example.test:41001 | `d138f0bdbb51f97d5e7c70c1e28fb132f376bdabb97a595b322e7ff586d7aee2` |
| 390 · 江澜 | 南湾 / tide-entry | tide.example.test:41002 | `f80c28ee37a7b4885fdb28067c5044ec3aa58de0f5fa87d4b5b8749a0162f17f` |

两个节点均未下发，默认「最近已应用版本」真实返回 no_applied_revision。显式选择已保存草稿后，两次预览均取该节点版本 2，返回对应入站、中心 A 和 B 资格。浏览器下载的 xui-subscription-base64.txt 与同次 artifact 逐字节一致；独立解码得单行 VLESS 链接，UUID、主机、端口、传输参数、节点及入站标签与预先保存的输入匹配。换另一身份后原导出对话关闭。两种宽度页面均无横向溢出。首次 PM 脚本在首笔下载后用通用标题定位截图，命中两个标题，保留原结果；改按实际三级标题截图后两组完整走通。验证到中心保存和真实文件，现场、连接代理与发行沿原岗位。

[桌面清单](admin-client-subscription/list-1440.png) · [390px 清单](admin-client-subscription/list-390.png) · [指定节点绑定](admin-client-subscription/binding-390.png) · [指定来源及地址](admin-client-subscription/export-390.png)
