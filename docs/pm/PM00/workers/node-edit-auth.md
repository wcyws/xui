# 已有节点编辑后的 SSH 认证复核

[#2324](https://github.com/wcyws/xui/issues/2324) 是 [#2318](https://github.com/wcyws/xui/issues/2318) 的同节点编辑结果。PM00-2318 集成、独验及管理现场。W00-2324 在 `/work/xui/.worktrees/w00-node-edit-auth-2324` 的已分配 detached 合同提交单写，交回直属 PM；唯一产品分支为 `codex/pm00-macvlan-2318`。基线为 `6b8c9d5e`。Worker 采用 Astra/medium，需在两个独立 SSH 握手间判断端点和原信任的有效性，保留原调用语义。双方使用自有 capi 环境。启动和通信按 `docs/README.md` 及其指向的 Role 工作方式。

## 管理员操作与结果

管理员在简中「节点」选择已有节点，编辑 SSH 地址、端口，必要时提供只用于这次验证的登录密码。同一地址或端口没变时也可以单独复核本次密码。保留原普通保存和不填密码的管理测试。界面提供清楚的显式复核操作，针对实际保存的同一 Node 和 Credential；有字段变更时先按原 PATCH 保存并明确保存结果。只改密码输入不发空 PATCH。不能以未保存的表单地址拨号。已保存而后续连接或认证失败时，管理员能分别看见保存与各次检查的事实。

受管节点用当前已存专用钥和可选本次密码对同一已核准对端分别验证。实际登录用户取原 Credential；原凭据类型及已有管理入口继续有效。只提供其中一种输入时显示实际检查范围。每种认证按新连接、真实命令与实际返回报告；连不上、主机信任待确认、对端不提供口令、认证被拒及成功应按实际能观察的事实表述，不把未尝试或握手失败报成密码错误。一个方法的成功不遮住另一项的结果，一种认证被拒且对端可信时仍能验证另一种。普通编辑和验证都不安装公钥、修改 sshd、安装组件、创建 Node/凭据/安全任务或重放原操作。本次密码仅进当前显式验证请求，绝不覆盖原凭据，不入 PATCH、URL、持久化、本地存储、回显或日志。

已有主机信任变化首先显示该 Node 原有的 409 候选，管理员独立核对端点、算法及指纹后选择确认或取消。复用原 expected_version、endpoint、algorithm、fingerprint，fresh observe、原 endpoint/version CAS；确认保存后由管理员独立再发起测试。端点、凭据或主机变化时不能把当前口令或已存认证交给另一身份，旧结果也不能标到新目标。保留已有关联 Task 与身份。正常保存成功、信任确认、SSH 成功、恢复安装各是独立的事实。[产品裁决](../../../core/PRODUCT.md#controller-运行与交付裁决) · [Node 修改合同](../../../core/PRODUCT.md#node-修改合同) · [用户原话](../../../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-29-日上午的部署接入与持久化)

## 生产接线与实现范围

`NodesPage → NodeOnboarding/NodeEdit → updateNode → PATCH → NodeUpdater → store/nodes.Repository.Update` 已处理四字段保存、端点变化的原事务标记及 pool 失效。`PersistedNodeManagement → test-ssh → NodeSSHTester` 清旧连接后执行 `true`、`uname` 和读取 `/etc/os-release`。原 `SSHTrustConfirmation → confirmHostKey → HostKeyConfirmer` 已实现 fresh observe 与版本确认。连接来自 `app.BuildController` 注入的共享 manager、`ResolveAuth`、`VerifyHostKey` 与 `sshtransport.Dialer`。现有 `NodeSession` 展示独立会话和信任快照比较，其首接接口在 `expected == nil` 时选 root 密码，非 nil 时只选 root 私钥；编辑须使用已存 Node、实际用户与当前信任，不能直接把该首接入参当编辑授权。复用现成传输、命令与安全错误反馈，保持原 bodyless 测试响应和无远端副作用的 PATCH。[原编辑](../../PM16/workers/node-edit.md) · [主机信任及四字段确认](../../PM02/workers/node-onboarding.md#4-同源信任旧数据并发与旧连接) · [现有接入](managed-onboarding.md)

1Panel `e7ef3574` 的终端主机 `operate/index.vue` 在连接字段变化时使旧测试失效，明确调用 `testByInfo`，另用 `editHost` 保存。上游 `f179365b` 的 `agent/utils/ssh/passwordless.go` 先用已存钥建立新连接，其安装和再次建连针对免密配置。复用 XUI 已有表单、现有 SSH 实现及原确认 UI，适配本次输入和独立结果；安装公钥是另一项显式恢复的动作，面板 HOME 和 ssh-copy-id 不承担 XUI 的逐 Node 信任。Worker 在此记录实际采用的路径与必要差异。[主机表单](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/terminal/host/operate/index.vue) · [1Panel 新连接](https://github.com/1Panel-dev/1Panel/blob/f179365b812f7c9de96bbf4c3ee5a1cffdf5afea/agent/utils/ssh/passwordless.go)

Worker 允许 `web/src/features/nodes/`、`web/src/pages/NodesPage.tsx`、`web/src/api/`、`internal/controller/{nodes,sshtransport,httpapi/nodes,app}/`、`internal/controller/httpapi/router.go` 中该调用的实际文件、其直接测试、`web/tests/` 对应验证与本任务文档。需要复用的 store/credentials、store/nodes、bootstrap 及旧 Task 为现有 provider；额外必要路径给 PM 定位。PM 维护领域 README、跟踪、发布与现场。Worker 使用自己的隔离开发输入，选择最小可运行验证，明确新 SSH 各认证、真实只读命令、信任阻止认证和确认后显式复核。提供 PM 可亲跑的正常页面操作及对应入口。首次真实集成报 checkpoint，随后交回固定提交与证据。区间止于本结果交付或实际身份/合同冲突，扩段、明显复杂化或恢复材料不足时先报 PM。Git/wrapper/子进程一律继承派工指定两项禁自动维护配置，fetch 带 `--no-auto-maintenance`，认证仅限逐请求官方 TLS 原主机，禁重定向。

## 正常入口与隔离开发证明

在简中「节点」选择已有节点，点「编辑此节点」，修改地址或端口并点「保存节点修改」。页面显示已持久保存的 Node ID。随后在该节点的「复核已保存节点的认证」中按需填本次登录密码，点「复核 SSH 认证」。仅复核密码时从已保存节点直接进入此处。原「测试 SSH 连接」仍单独可用。

复核消费原凭据列表的 ID 与更新时间。请求中显示的 Host、端口及凭据是服务端前置条件，实际拨号和用户名取持久数据。每项只配一个 SSH 方法，直接用原 ResolveAuth、Dialer、VerifyHostKey、ReadSSHTrust、runCommand；每次新连接执行 `true` 并取退出状态。浏览器每次按下复核即清除密码。若显示原 409 候选，先从独立通道核对端点、算法及指纹，再选择确认或取消。确认仅保存信任。要复核本次密码，需重新输入并明确点击复核。未有信任记录的节点保留原 SSH 测试入口。

实查上述 1Panel 两个固定提交及上游 HEAD `f179365b`。两个版本的主机表单均显式区分保存和测试，上游测试另带免密选项。XUI 直接复用 NodeEdit 的 PATCH 与 PersistedNodeManagement 的按目标失效、SSHTrustConfirmation 和四字段确认，增加独立的 `POST /api/v1/nodes/{id}/verify-auth`。1Panel 的安装步骤和首接的 root 用户选择均不进该调用。x/crypto/ssh 使用 go.mod 原版 v0.54.0；仅当对端列出的方式和握手终态足以判断时才区分未提供与拒绝，其他握手失败单列。

Linux 开发复现需 Go 1.25、Node/npm；页面证明另需已安装 Chromium 的 Playwright，将下列模块路径替换为本机绝对路径。从本树运行：

```sh
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
npm --prefix web ci
node web/tests/NodesPage.component.test.mjs
npm --prefix web run build
XUI_EDIT_AUTH_PLAYWRIGHT=/absolute/path/to/playwright/index.mjs go test -count=1 -v ./internal/controller/app -run '^TestEditAuthExistingNode$'
```

[隔离集成测试](../../../../internal/controller/app/edit_auth_test.go) 创建临时 SQLite 和新生成的用户钥、主机钥，本地 SSH 对端以非 root 登录用户核认证，并实际执行只读命令。[浏览器操作](../../../../web/tests/node-edit-auth.browser.mjs) 打开构建的正常页面，保存端点、核独立测试主机指纹、确认后重新复核。已观察已存钥与本次密码分别成功、分别被拒时另一项成功、只验存钥、仅公钥对端未提供密码及断开监听后连接失败。旧目标或旧凭据时间戳在认证前受阻；确认期间对端认证计数保持，复核前后库内全表和 schema 一致。PM 在首次交付 `87fbfa8c` 发现凭据重命名会清空管理区准备输入。退修中将编辑复核的口令、结果与错误单独失效，原管理区仍按实际认证变化处理。完整 NodesPage 组件回归通过，并验证普通 SSH 候选在重命名后仍可见、列表重读后迟到的复核结果被丢弃。NodeEdit、构建及上述 Chromium 与新认证集成已复跑通过。开发证明使用本岗合成目标；PM 按下节保管现场并独验。本任到固定提交交直属 PM 为止，下一接续点是 PM00-2318 用原第二库从正常页核对既有身份与实际密码策略。

## PM 现场条件与后继

PM 现场独立确认现有两份 `/data` 配对的原 Node、Credential、Task 及 trust。第一份的 `ea229c4a…` 为已过密码认证、管理组件下载失败、公钥尚未安装。第二份的 `835ed836…` 在收紧阶段恢复，后来明确操作 `953240e9…` 成功。两库各保留其真实原结果。PM 在第二库完成了固定版本 `4829475c` 的正常页面实测。旧端点的信任版本为 1。原节点保存新 IP、端口，版本 2 待确认，实际 ECDSA 候选匹配独立读取的目标主机。明确确认到版本 3，另一次复核得 `saved/publickey=verified`（新连接执行 `true`）、`provided/password=not_offered`。服务器实录了原专用公钥；独立连接也只得到 `publickey`。新浏览器在编辑后端点以原 Credential 免输入读到 Linux / Debian 12。再从 UI 改回原端点，版本 4 经确认到 5，复核及另一全新浏览器回访均通过。两份原 Node、凭据和旧 Task 行未改，两套 DB/key 原位。中心退出并归还借用地址，原来宾经固定 SSH 实核 Node、服务、核心和配置摘要及健康。首版仅重命名凭据会清空原管理表单，PM 在既有组件测试复现；修正版通过完整 NodesPage 和 NodeEdit 回归。现场镜像以固定提交离线重编生产 Controller 和内嵌 SPA，复用已核 Alpine 与四个双核工具二进制；此前的空机首接、重建和密码策略阶段仍按其原版本追溯。[PM 现场操作与独立结果](https://github.com/wcyws/xui/issues/2324#issuecomment-7250595532)

以下为 #2324 收口时的现场和当时的接续安排。第一库恢复归 PM。当时专用 Debian 的实际管理标记和唯一已装公钥属第二库，口令已关闭。项目目标目录仅有在役 rootfs 和工具，宿主来宾快照列表为空，本地引导树无当时 sshd 主机钥。当前没有已核对的首库下载前同机可恢复副本。仅凭相同主机指纹也不能把两套管理身份等同。第一库要先保全第二系统本体和独立恢复；取得与首库旧目标一致的可核空基线，或由 PM 分配属同一逻辑 Node 的独立可恢复替换目标，在原 Node 上显式改端点、独立核对可信指纹、确认并复核该机当前可用的管理员认证，验证目标无其他受管身份及实际下载条件。随后在原库另行明确发起下载失败的同节点恢复，使用原专用钥、保留旧 Task、新操作关联原 Task，核安装、新钥和恢复管理，最后验证第二库仍能独立回访。当前已有 `ContinuePasswordPolicy` 仅覆盖明确 restored 的收紧，下载失败缺少这项显式续接实现。本 Worker 交付编辑的只读认证结果，后续安装恢复由同一 PM 按实际身份和可行现场单列安排，禁止第三库。本任 PM 仅到本合同 checkpoint 后的首次有界编辑认证或实差；到界交直属主管。UI 备份、手动 DD/Omnitt TCP、双稳定核配置和代理、可取得的固定项目继续由 #2318 集成。

第一库后来核实旧 Task 缺首次绑定，现有恢复只在首接已留原凭据和公钥指纹时可用。两种输入各自的实际结果见[下载失败恢复合同与独验](onboarding-download-recovery.md#固定集成与-pm-独验)。
