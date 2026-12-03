# 公共部署核对与同机回访

PM16-2342 集成 C29-F10，回访复用 C29-F17。唯一 W16-2368 在 /work/xui/.worktrees/w16-admin-deployments-2368 detached，基线 cdae0474 加本合同；唯一产品分支 codex/pm16-admin-workspace-2342。按 docs/README.md 唯一入口、本域 WEB 的部署和任务合同、PRODUCT 的中心保存与节点应用、Task 列表与 Controller 交付以及 12-02 中文交互、12-01 安装原文执行。配置 Astra 6.2 medium。通过 role-mailbox 向直属 PM 首报、交回。[研发任务](https://github.com/wcyws/xui/issues/2368) · [公共工作区](https://github.com/wcyws/xui/issues/2342)

从公共清单或旧 /deployments?node_id= 进入所选机器，像节点编辑器一样读取生产 reviewPush，展示同机目标、内核版本、完整最终 JSON。允许取消，无任务；显式确认只用本次已展示 review 的节点和 digest，保持后端重新核对/冲突语义。切换或迟返回不串目标，受理后重开原 Task 及日志、同机部署记录、运行观察和既有总览代理检查。保原来的手动精确刷新和合法调用、旧深链、rich history 原合同。正常生产查询走 listTaskRecords。参考并直接复用 XrayPage 核对/确认、NodeDeploymentResults、已有管理模板与原列表/确认控件。保既有实现和兼容，需调整共享读侧/组件时经 PM 向主管协调。现场来源见 #2342/7365376628、#2341/7365059852 与 7365117611。

W 可写 web/src/pages/DeploymentsPage.tsx、必要的直接部署专用 web/src/features/deployments/ 组件、web/tests/DeploymentsPage.component.test.mjs 和本合同的实际接线与验证。W 只用自己新建的本地中心和输入。在 1440 与 390 经实际内嵌页选机、核 JSON 与当次响应、确认体/原 ID、取消前后、换机和历史；保存实图、原请求/回执与 PM 用独立输入重走的方法。首次检查点为生产选机→核对→取消/确认，阻塞保原失败。实际版本和适用上游差异记在本任务。保留现有调用和全部业务，未决业务删除经直属处理。PM 自管真正 SSH/Agent/Core、运行修订和同来源实际代理；Worker 不占现场、不用前任资料。按 DELIVERY 到界交回固定提交、证据与写权；依赖或来源变化沿直属上报。PM 在独验后更新本段领域事实及获准的 STATUS，验收合入、归还单写。整套冷装重建发行沿 #2357，DD 来源沿既有决定。

## Worker 接线与实测

页面提交 `5284179ec531fae4fa0f9c7aec7a93c5ada6c5a6`。基于 `684fa860` 的 SystemPage 简中选机控件显示名称、地址与 ID，沿用已登记 1Panel 多机界面。对照 1Panel 固定 `a2d00b6a` 与本次上游 `b6b40ab6`，两版 `frontend/src/layout/components/Sidebar/components/node-drawer/index.vue` 均为 blob `38469356`，以名称和地址辨认目标。公共页用节点 ID 更新原深链。配置展示与提交直接复用 XrayPage 的 `reviewPush`、无损 JSON 格式化、取消与 `pushNodeConfig(review.node_id, review.digest)`；按选机重建核对区，隔离迟返。后端 ConfirmPush 重新编译并比较摘要。保留手动按首次受理 ID 刷新，展示九字段、原始载荷和详情/日志链接。生产同机记录复用 NodeDeploymentResults 与 listTaskRecords，持久运行确认和总览代理卡仍由原页面读取；显式注入的 rich history 仍使用原 TaskCard/Logs。

主管 6747、直属指令 pm16-sup6740-policy 追加两处限定写权。`1c3e53165cf83eed0fd4b8c6daca08f11f6509d5` 将首次下发的策略来源提示直接链接到该行节点，指向核对、确认、刷新和原任务；同步 PolicyEntryPage 的对应导航和请求断言。原 PATCH、计量、旧合法 Push API 及其他指导保留。两个组件测试、restApiClient 合同测试及生产构建通过。

### 两个宽度的真实回执

自建回环 Controller、独立新库/配对密钥。两台测试记录各用独立回环地址、SSH 端口、业务端口、API 端口及出口标签，使用 Xray 26.7.28。浏览器从内嵌 SPA 的公共清单和旧深链选机，把页面完整 JSON 与该次生产响应逐项比较，另核预定目标地址、业务端口及标签。两宽均经过取消、换机并重新核对后才确认。

| 宽度与目标 | 确认体中的原 digest | 当次 HTTP 202 Task | 取消前后任务数 |
|---|---|---|---|
| 1440 · 溪桥 · 127.0.0.2:42131 | `448b8c86ca18a12f8089521de6042dfa35b2bcb2e7c0422e9469212f7773c6b2` | `d97ad68f11696f644aac6ae05a461c43` | 0 → 0 |
| 390 · 松湾 · 127.0.0.3:42132 | `461d11a9986193658b4692d0487ebb3a0a212c9ed5bf7da47db5945e3462f0d2` | `2500bc6b834cab89feca8425874c701d` | 1 → 1 |

两次取消均为零 POST。每次确认各一次 POST，后端分别分配目标修订 `6b9491b38821173d5defb2e584d90378`、`42c5cfcd9fd72f1d7f1b637d30b2ab77`。两个回环目标无 SSH 服务，原任务均为 failed/upload、传输 0 字节，未取得节点实际运行修订。每次从受理入口精确刷新，在同机历史重开最初的 ID，展开的四条日志逐条核库、SSE 与页面的序号、来源、消息和时间；另机结果不含该 ID。实际进入同机持久运行确认，再从总览核到相应代理检查卡。两个宽度均无页面横向溢出。最终产品 `1c3e5316` 同库同钥重启后，两份原任务与四条日志分别在新浏览器回读。SSH、Agent/Core 的实际应用和代理收发由 PM 独验。

冲突核对使用溪桥已展示的真实 review，然后经生产 PATCH 改业务端口，再按原摘要确认，返回 HTTP 409 / CONFLICT、request_id `a4fa7433ff9027c0ced6e2f4456d544e`，前后两个 Task ID 完全一致。重新核对才看到 42999，取消。另在浏览器暂留溪桥真实 HTTP 200 的 review 响应，切到松湾并显示松湾 JSON 后释放旧响应，松湾完整 JSON 保持一致；组件另验 A→B→A 的迟返。首次种子草稿误用了 tcp，原 validate 明报 transport_unsupported；按实际 Xray 草稿输入改为 raw/Raw 后正式测试。桌面首次探针未展开日志而超时，保留第一轮 HTTP/截图，之后只读同一原任务。桌面补读采集器等待流式响应正文时已停止，随后按同一 ID 独立收取 SSE 与展开日志。

原件位于此 assigned 工作树的 `.local/w16-2368/`。按 1440/390 前缀取 `-review.png`、`-accepted.png`、`-original-task.png`、`-history.png`、`-wire.json`、`-cancel.json`、`-accepted.json`、`-events.sse` 和 `-final-reopen.txt`；`1440-readback.json` 保存仅仅读回的请求，`persisted-logs.json` 保存同库对应行，`conflict.json` 与 `late-review.json` 保存冲突和迟返原文。隔离环境及配对材料留原处。

### 用独立输入复走

1. 构建产品内嵌 SPA 与 Controller（仓库入口 `web/build-production.sh`），在独立中心选两台有不同地址、草稿业务端口与出站标签的持久节点。先记下两台节点 ID、预期内核/端口和原任务 ID 列表。保存中心草稿及各自额度。
2. 1440 从公共「部署应用」选第一台；390 从另一台旧 `/deployments?node_id=…` 进入后切到第二台。点「核对下发配置」，用浏览器网络记录核对本次 GET 的节点、版本、完整 JSON 与预定业务字段。取消并比较前后任务 ID；切到另一台再回来应重新核对。
3. 确认一次，比较 POST 地址和 JSON 体的 digest 与刚展示的 GET，保存原 202 ID。点击「刷新」和「查看原任务详情与日志」，展开「详细日志」，再从该节点部署结果重开同一 ID。换到另一台核历史范围；点持久运行确认核目标，沿运行总览的同名同地址卡检查实际代理。PM 用自己的现场输入独立对照修订、运行与代理收发。在复走冲突时先保存本次 review，再从独立会话改对应已存草稿，按原摘要确认并核 409 及零新增任务。

## PM 独立验收

PM 从固定公共页面 `5284179e` 构建正式内嵌中心，用自己的两个节点、独立身份、中心库和 SSH 管理钥验证。1440 从节点行「更多操作 → 部署应用」进入并切换目标，390 从原 node_id 深链进入真机。两宽核对各自不同的已保存配置、目标 ID、端口和 Xray 26.9.9，取消前后任务集合一致，零 POST。再次核对后每个目标确认一次，POST 体仅带该次响应的 digest。两宽均从受理链接及重开的同机历史进入同一原 Task，无横向溢出。最终 `1c3e5316` 还将策略来源提示连至对应机器，PM 独立执行部署组件及策略导航测试通过。[桌面核对](admin-deployments/desktop-review.png) · [390px 核对](admin-deployments/mobile-review.png)

- 汀洲的回环 SSH 端点未监听。原 Task `01cfcfaf744182bf2c1612cf4a1de8d7` 停在 upload，传输 0 B。
- 青岚为 xnode-1 上新初始化的独立身份 `2fc571a8491bd984d03658d6afca55fb`。原 Task `4a0e57a8b8c3a400638950f4f54b9a4b` 实际传输 5363 B、SSH 退出 0，终态 succeeded/applied。远端 inbox 的 core-config 与同次页面及 review JSON 完整结构相等，规范化内容 SHA-256 为 `41adcec1bc64e126dd372853bc1d72ec22cc06b4eed3aa8d4cdeef4558f0bff6`。原回执的 runningRevisionId、节点数据库 running_config、实际运行的 Xray 26.9.9、中心持久运行观察一并核实，修订为 `b7bcaf7bd42e87cf2b25598e52313de9`。
- 中心用该修订、所选节点、inbound-1、同一客户端和 38681 端口，从 applied 导出 Xray JSON，中心观察为 observed_allow。官方 26.11.9 客户端经该入站访问受控 IPv6 目标，目标实收来宾 IPv6 来源与一次性请求，客户端收到含该请求正文的完整响应。第一次以私网 IPv4 为业务目的地址超时。沿公共页进入总览、选择相同身份和入口，固定 Google HTTPS 检查另得 failed / proxy_https_request_failed，结果携带同一修订与实际观察时间。
- 原 /etc/xui、/var/lib/xui inode，Agent/Core 配置、两个程序和两份 unit 摘要已还原。新连接核原 Node、安装 Task/Plan、原运行修订 `495bd5a80d28b60c60450d80c8acc794`、SSH key-only、Agent 数据库及 Core 健康。三处原试用各 200；临时安装、监听及现场登录公钥已清除，authorized_keys 原摘要复原。现场已交还主管。完整原件在 PM 本次独立目录 deploy-6738，配对材料留受限原位。
