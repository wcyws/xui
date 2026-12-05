# 在所选机器办理系统运维和从备份恢复中心

PM16-2342 集成，W16-2366 实现 C29-F13，回访沿用 C29-F17。[Worker #2366](https://github.com/wcyws/xui/issues/2366) · [公共工作区 #2342](https://github.com/wcyws/xui/issues/2342)

从公共节点清单按名称选定机器，进入原运维路由，按事项打开所需工具。公共系统维护也可选机打开节点工具，另有独立的中心备份恢复和跨机 TCP 入口。原快捷命令、受控模板、系统、DD、TCP、中心及节点恢复各按自己的目标、动作及影响确认。切事项、切对象或取消使旧确认失效；旧链接和原任务入口沿原流程回访。

「快捷命令与执行」主区用名称和 SSH 地址辨认所选机器。最终确认仍显示名址、完整原命令与执行影响，并可按需展开准确节点 ID。原确认才提交，取消只关闭确认。受理回执从「查看原命令任务」打开原 Task，稍后换机也依该 Task 查看原目标和日志。[展示与确认 #2394](dashboard-command-display-2394.md#c29-f13--系统维护) · [原命令合同](../../PM13/workers/custom-command.md#system-确认与既有行为)

按 docs/README.md 唯一启动链，用户 12 月 2 日原话与 12 月 1 日裁决、PRODUCT 的中心/节点备份与 Task 章节、原 provider 及 PM13 命令、PM14 controller-recovery 和 node-recovery 直接合同核业务。复用 1Panel e7ef3574 的 terminal/index.vue 分项选择、setting/snapshot 独立操作及原 XUI 控件，按已核上游 b6b40ab6 与当前 React/接口事实适配。证据入口及旧候选见 [主管两宽与中心恢复](https://github.com/wcyws/xui/issues/2341#issuecomment-7364479884)。

允许 web/src/pages/SystemPage.tsx、web/src/features/system、直接相关路由、节点/全局运维导航与样式、必要原 API 成员、直接回归、本文件与本段实图。由 W 单写其 detached 工作树并交提交，PM 的原分支为唯一产品 PR。PM 维护 README 与独验后 STATUS。删除业务须原用户确认，保已有业务与兼容。共享/跨域新路径举实际依赖交 PM 协调。

在桌面和 390px，以各自可辨认的目标从节点清单按事项办一次可恢复运维。使用正式 Controller/SSH/Agent、自己的合法密钥及隔离库，独立预设预期机器及效果，取最初 202 ID、重开原任务、持久日志和机器实际结果。另从独立中心下载、选同一原附件、预检、明确确认，按原 Task 验证数据库确已装入、字段恢复及逐节点协调结果。离线 partial 保原事实。W 提供可由 PM 用全新输入自行运行的薄材料、依赖和实际截图，首次生产入口接通即报告；PM 亲跑关键流程、合并并收口。无需保全或操作旧证书私有配对，使用独立自建测试目录。NAS、xnode-1、三试用和其他指定保全资源不在本次现场授权内。确需现场则先报 PM 目标、操作、恢复、单写；其余可做步骤继续。公共部署预览/运行修订、合法 DD 来源、最终同版交付由原任务另行接续。

## 实际接线

节点清单从「更多操作 → 节点运维」或节点名进入工作区，沿 `/nodes/:nodeId/system` 办理，回清单保留筛选。从工作区切换机器仍在节点运维。公共 `/system` 的「节点运维」「中心备份与恢复」「TCP 线路调优」各自打开对应作用域。节点事项选中后只打开原面板，内核列表、默认启动项和受控模板在打开相应工具时读取。中心备份恢复可独立于节点清单使用。

移植 1Panel `e7ef3574` 的 `terminal/index.vue` 活动项与对应面板挂载、`setting/snapshot/index.vue` 独立打开备份、导入和原任务查看。上游 `b6b40ab6` 的终端分项已移到 `CachedTabs`。XUI 使用 React 当前选项及原面板，直接复用原 REST、SSH/Agent、TaskRecord 和 TaskLog。切事项清本次确认，切机器按原节点读取代使旧确认失效，原请求锁保留到 Promise settle。中心恢复分别呈现装库事实、各节点补账及原 Task，保留可展开的完整回执。[终端分项](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/terminal/index.vue) · [上游终端](https://github.com/1Panel-dev/1Panel/blob/b6b40ab6edc08b726a85f750a7decaa86bf29f28/frontend/src/views/terminal/index.vue) · [快照](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/setting/snapshot/index.vue) · [GPL-3.0](../../../../web/src/LICENSE.1panel)

## Worker 生产验证

固定产品 `ea020b1949e8aed87c0b337a89594019cf170dcf`。Go 1.27.1 构建的内嵌 Controller SHA256 为 `f8cb82881888cd57ec153962eff2c41c017fba6b88733fbce5afbd376eb4f97a`，Chrome 153.0.8010.12。两座 Controller 用各自新数据库与配对钥。三套回环 OpenSSH、CLI/Agent 和 Node 库用项目临时 chroot 和各自新 SSH 密钥。测试输入在运行前确定，使用命令文件内容、独立 HTTPS 实收和恢复前保留值核对结果。

| 视口与流程 | 首次受理 Task | 独立观察 | 实图 |
| --- | --- | --- | --- |
| 1440px，澄江，保存并载入快捷命令、核对及执行 | `68f09cee228f6d71f03a6e3fb018b299` | `succeeded/completed`，退出 0，6 条持久日志。文件只在澄江，内容与预设相等。取消、切事项和切机器均无新增命令 Task。 | [事项](assets/admin-system-operations/desktop-workspace.png) · [重开原任务与日志](assets/admin-system-operations/desktop-task.png) |
| 390px，临川，预检及确认受控 HTTPS 模板 | `f4ef5aa8bf124a6d3ae593d5e5407fcc` | `succeeded/completed`，退出 0，5 条持久日志。临川独立信任该测试接收器，接收器只见一次约定路径的 200。取消清空一次性输入。 | [事项](assets/admin-system-operations/mobile-workspace.png) · [核对](assets/admin-system-operations/mobile-confirm.png) · [重开原任务与日志](assets/admin-system-operations/mobile-task.png) |
| 390px，独立中心下载、预检并确认同一附件 | `ce0a452f6f373c638fb767f4f56b2695` | `database_installed=true`，两条 Node 原值从包中装回，备份后的离线节点别名修改回退。青湾 `complete`，松岭 `unknown`，总结果 `failed/partial`，原 Task 无日志。 | [核对](assets/admin-system-operations/center-confirm.png) · [装库和协调结果](assets/admin-system-operations/center-outcome.png) |

三条任务均核首次 202、链接、重新打开的实际详情 ID、精确 GET 和 SSE，并对照停止进程后 SQLite 的原记录与有序日志。两次预检和一次恢复上传使用与下载附件相同的 SHA256，第一次预检取消时无恢复 Task。已跑 `SystemPage`、`CommandTemplatesPanel`、`ControllerRecoveryPanel`、`NodeDDPanel` 的直接组件回归以及正常生产构建。

首次生产证据的消息箱检查点 `6735`。本工作树 `.local/system-operations-2366/fixed-ea020b19/` 下的 `verified.json`、`runtime.json`、`sqlite-task-readback.json`、`sqlite-recovery-nodes.json`、`center-upload-check.json`、`desktop-machine.json` 和 `receiver-requests.jsonl` 对应上述结果。早期准备、脚本字段和观察方法的错误保存在同目录的 `preparation-*`、`run-01` 至 `run-05`，其中 `run-05` 的应用实际已恢复，Playwright 的网络层 postData 未提供文件字节。固定场在真实 fetch 发送前读取同一个 File 的字节，并照常发送真实请求，保留服务端实际装库。原附件、各场测试库和配对材料留在权限 0700 的实验目录。

## PM 使用独立输入复跑

从集成的产品源构建正常内嵌 SPA、Controller 和 Node 二进制。复制示例输入，先填写自己选定的两套节点名、标记、stderr、HTTPS 路径与用户名，以及恢复前、编辑后的别名和在线节点名。入口生成独立测试钥匙、密码、证书及数据库。所需环境为可非交互 sudo 的本地 Linux、OpenSSH 服务端和 ssh-keygen、OpenSSL、curl、ldd、Python 3、Go、Node 和 Playwright Chromium。运行目录的完整路径须无空格，父目录须已存在。示例使用安装 Playwright 的独立目录。[示例输入](../../../../web/tests/system-operations.example.json)

```sh
mkdir -p .local/system-ops-pm/bin
cp web/tests/system-operations.example.json .local/system-ops-pm/independent.json
# 先用自己的测试值填写 independent.json。
CGO_ENABLED=0 bash web/build-production.sh
CGO_ENABLED=0 go build -o .local/system-ops-pm/bin/ ./cmd/xnode ./cmd/xnode-agent
npm install --prefix .local/system-ops-pm/browser playwright@1.65.2
.local/system-ops-pm/browser/node_modules/.bin/playwright install chromium
python3 web/tests/system-operations.local.py \
  --input .local/system-ops-pm/independent.json \
  --root .local/system-ops-pm/first-run \
  --controller web/xpanel-controller \
  --node-binaries .local/system-ops-pm/bin \
  --playwright .local/system-ops-pm/browser/node_modules/playwright/index.mjs
```

也可通过 `--chromium` 给定自己的 Chromium 路径。看三份首次 202、手动重开后的 DOM、逐条 SQLite/SSE 日志和机器观察，再判断 `verified.json`。本地命令模板经过产品 Agent，中心在线节点通过该 Agent 的真实快照完成补账，使用空贡献且未布置 Client 策略同步场景。DD 实际重装、TCP 实际修改、节点完整恢复及其它旧操作的现场结果取各自原合同和固定实测版本。

## 本任交回

本任结束于固定提交、真实浏览器三条结果和可替换输入的验证入口。实际 PID、监听与 Agent socket 已排空，静态证据留在本工作树。Worker 到界将单写执行交回 PM16-2342；PM 在自己的工作树、独立来源和新库上核关键流程，负责产品合并与验收。整套用户安装及同版本运行沿 [#2341](https://github.com/wcyws/xui/issues/2341) 与 [#2357](https://github.com/wcyws/xui/issues/2357) 接续。

## PM 独立验收

在集成候选 dc7da850 构建正式内嵌页面。PM 在派工后独立准备两台可区分的回环 OpenSSH 端点及各自的钥匙、预期文件内容，另建一个含两台离线节点的恢复中心。

| 视口和机器 | 首次接受的命令 Task | 原附件恢复 Task |
| --- | --- | --- |
| 1440px 岚桥 | 8f26bfcd5b55ed22c64a315148354518 | 933836632b540536791203f18a2e2320 |
| 390px 石渡 | 77ac2fbb4ddf3d7594ad3bf67e72d2a6 | 7ea09c458a38bcc57765d8560165871d |

两宽从节点清单「更多操作」进入该机，核对命令及目标，取消后原任务数保持。再次明确执行后按最初 ID 重开详情，退出 0，持久 stdout 与该机独立预存标识一致，实际写入的文件内容匹配。中心两宽各下载原附件、修改并读回备份后的别名、选择原附件、预检和显式确认，重开原 Task 均为 failed/partial、database_installed=true。两条原节点 ID 及备份时的别名确已恢复，两条离线补账均为 unknown。桌面程序转发的中转与落地均可分别确认；手机 DNAT 中转只转发，只能确认落地节点。逐台检查并取消后没有新增 Task。现场线路参数未改动。

进程关闭后从两个独立库重读四条原任务，已撤销两台机器的本次文件写入并核四个监听释放。PM 原始响应、重开详情、两份附件、现场画面及预置输入留在本岗 system-ops/independent；SSH 与数据库钥匙依原保管。最终同版安装及公共部署另循 #2357 与 #2342。
