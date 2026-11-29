# 已保存节点在组件下载失败后从管理页明确继续

[#2326](https://github.com/wcyws/xui/issues/2326) 承接 [#2318](https://github.com/wcyws/xui/issues/2318)。W00-2326 由 PM00-2318 创建，唯一产品分支 codex/pm00-macvlan-2318。基线 269be75d；Worker 在分配的 detached 开发树实现并交回固定提交，PM 独占两份现场和合并。Astra/high 用于审核已有失败与当前远端身份、持久凭据和恢复会话的交界。原完成任务沿其原证据保全。无获准实现债。

## 管理员操作与完成条件

1. 原 Node 首次真实密码登录后管理组件在下载阶段明确失败，初始结果为 management/failed、initial_login=verified、key=saved、password=unchanged，内层为同 Node、既有非空 Plan ID、failed/download/download_failed。旧版回执可以没有 ssh_identity，且内层远端下载错误回执的 node_id 为空，外层 Bootstrap 的 node_id 正确。原 Task 和 Credential 按原值保全。此结果与已经 managed、key=verified、password/restored 的继续收紧流程分别处理。未知、非此阶段或有安装事实不能用空机下载失败继续。
2. 进入原节点的管理/编辑，保存端点，经既有主机候选、fresh 观察与版本 CAS 确认，单独复核已存认证及本次密码，看到实际逐项结果。用户可有意识地确认替换对端。原节点管理页向管理员显示原失败、当前目标、使用本节点现存专用钥和安装/密码策略的影响。管理员在核对当前认证后另行按明确的继续操作；确认主机、编辑、验证本身均不得安装或恢复。当前密码仅用于此次正确对端，可按需再次输入，不能保存或放入 Task/日志。
3. 服务端取该库的真实 Node / 当前 Credential，使用原节点持久的专用钥，绝不重新生成、替换或借用其它节点凭据。绑定界面所核节点、凭据和可信端点；已换端点或凭据的过时请求必须在发送认证或执行变更前被阻止。新接入在创建 Credential、Node 和原 node.onboard Task 的同一事务，把实际原 Credential ID 与新生成 SSH 公钥的 SHA256 指纹存入原 Task；队列、进度、失败及重开均保留这两项。下载失败的独立继续须从原 Task 的持久绑定核对当前同 Node、同凭据和实际公钥，再核本次可信端点与单独认证。既有的成功认证字段 ssh_identity 继续表示其原有意义。

   PM 在第一库核了首接页面回执、原 Task 完整 payload 和两条 runner 日志，以及 System 正常下载的时间点包。原失败在安装公钥前，回执及日志只有 Node、Task、计划与失败阶段；可取得的包已晚于端点编辑，仅含导出时的库和配置。没有从正常产品取得该旧 Task 接入时的原 Credential ID 及公钥指纹。管理员可继续看旧结果、编辑、信任及分别验证当前认证。对于这样缺历史依据的记录，在管理页具体说明缺项并阻止依赖该依据的安装；服务端同样不创建恢复 Task、不发起远端写入。禁止回填或重放旧 Task，不用现绑定、名称、时间、现认证结果、另一库或 PM 私料推断。已有完整绑定的失败按本节 2–4 正常继续。
4. 新操作关联原失败 Task 和触发它的确切前项。保留原 Task，重开/重复点击不再次执行；处理中断按真实阶段保留未知并只读回原操作。新 SSH 实际认证，核受支持的空 Debian、可继续阶段与无其它管理身份。复用 BuildBootstrapPlan 和已有 ExecutePlan、固定官方版本/摘要、空机与已安装保护、原新公钥安装、新连接核钥和恢复后收紧/失败恢复。安装使用新操作 ID，保留原 Plan 及准确的远端结果；旧任务不重放，不新建第三套控制数据。结果区分实际下载/校验、安装、密钥和密码状态。正常新浏览器从节点管理用已存钥回访。
5. Worker 提供可重复运行的隔离开发证明及实际页面操作材料，覆盖正确旧失败形状、独立新操作、已有管理状态或过时身份拒绝、重复准入与原收紧入口。最先能证明的真实集成先报 checkpoint。PM 用本岗独立输入和固定提交亲验正常页面、真实 Debian、自下载、新连接，以及两库各自的管理回访和归还。安全恢复与固定双核、UI 备份、手动 DD/TCP、发布的总体责任见 #2318。

## 复用、范围与交回

完整产品语义取 PRODUCT 的「Controller 运行与交付裁决」「Node 修改合同」「节点自下载与执行前校验」，架构取 ARCHITECTURE 中 /nodes、SSH trust、Bootstrap 与 Task 单 Dispatcher。直接合同为 [首次接入](managed-onboarding.md)、[编辑认证](node-edit-auth.md)、[Bootstrap 下载与管理](../../PM03/workers/bootstrap-managed-node.md) 的下载/安装/Task 章节。1Panel 的固定 ConfigurePasswordless（f179365b）使用初始认证安装公钥后重开连接；XUI 已实现专用钥、可信端点验证和留原连接恢复。直接复用本树 internal/controller/bootstrap/{onboarding,password_policy,download,service}.go、sshtransport/{onboarding,edit_auth}.go、C00 app/registry、C02 httpapi 与 Nodes 中文管理和 Task 观察器；具体差异及来源随本任务更新。保护空机必须用原执行前校验，不要借 RetryRoot 跳过现有安装保护。

Worker 可写 internal/controller/{bootstrap,sshtransport,httpapi/bootstrap,app} 本结果直接调用文件及其同包验证、必要的 httpapi/router.go，web/src/features/nodes、web/src/pages/NodesPage.tsx、web/src/api 的直接 DTO/入口、web/tests 对应验证和本文件。本次复核复用原 verify-auth，允许在 internal/controller/nodes/edit_auth.go 的 EditAuthInput 加入可选 trust_version。恢复管理页把显示端点的信任版本传给独立认证，服务端在发送认证前核对；此前合法的省略字段请求维持原行为。复用现成 nodes、credentials、store、task provider。其他必要路径说明真实调用交 PM 原位决定。PM 维护领域 current、独验、Issue/PR 和现场。Worker 不访问 PM 私料、NAS 或任何实际场地，只用隔离开发输入，不启动 helper。开发通过入口的样例不造实际现场原始数据。包括失败在内保留固定提交、最小命令、真实边界，交直属 PM 判断。

6026 续任由 PM 在 #2326 落实 6023。原 W 延用已复现的换凭据反例，在原 detached 树做本节 1–5：无历史绑定的旧失败由 UI 和服务端准确说明/拒绝；有绑定的新接入在所有阶段保留身份，并在符合其余前置的下载失败后由管理员明确继续。用独立合成／开发输入验拒绝与正常分支、保留旧行并交固定开发结果；W 不访问两份现场。首个真实接线 checkpoint、固定结果，或新的产品/恢复冲突即按原链报告。PM 本任到可执行合同及首项独立备份/构建推进，或较早的新冲突，由主管决定下一有限区间。

## 旧失败回执的身份反例与接续

在合同提交 `d26df8c1` 上，首接事务生成本节点专用钥并关联 Node。下载失败发生在公钥安装和写入 `ssh_identity` 之前。节点编辑支持变更 `credential_id`，仅变更凭据时保留已确认的主机键及版本。信任快照读取当下的节点凭据。这三处可以沿 [首接事务](../../../../internal/controller/app/onboarding.go)、[接入阶段](../../../../internal/controller/bootstrap/onboarding.go) 和 [Node 更新](../../../../internal/controller/store/nodes/update.go) 核对。

[定向反例](../../../../internal/controller/app/onboarding_legacy_identity_test.go) 使用临时 SQLite 和回环 SSH 服务。两次生产首接准入分别生成 A、B 两把专用钥，测试在服务外保留两份公钥供对照。A 的原 Task 使用独立构造的旧下载失败回执，外层有 Node ID 和 Plan ID，远端错误只含阶段、结果与错误码。通过生产路由保存端点、确认主机、复核，再用普通节点编辑交换两节点的凭据，各自仍只绑定一把钥。对端实际观察到 A 公钥、随后观察到 B 公钥。两次复核均为已存公钥被拒、本次密码通过并执行 `true`。同一 Node 的受信端点、主机公钥、confirmed 和版本保持相同，原 Task 全字段一致。开发证明使用合成失败回执，未执行组件下载或安装，也未读取现场输入。

在本树、Linux 和项目 Go 工具链下执行：

```sh
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
go test -mod=readonly -count=1 -run '^TestLegacyDownloadFailureCredentialBinding$' -v ./internal/controller/app
```

本任在 6019 交回具体身份冲突。PM 通过 `pm6016-identity-repro` 将余段限定为上述已启动的反例及固定证据，6024 是隔离入口观察的 checkpoint。本次只接续到这份输入和观测可复验，两把钥的独立来源及旧 Task 的原值都由同一测试持有。下一接续点由 PM00-2318 沿 #2318 落实旧任务原钥的可验证依据，再经原 Worker 定界。原管理页显式恢复、下载安装、两库回访与现场独验仍待后续。

## 定界后的正常开发入口与固定证明

本任从 `148cc10c` 续接，合同来源 `fc0565ba`、`482a8c05` 分别集成为 `33299b44`、`943c664a`。6031 核了首接事务和原 Task 阶段更新，6039 核了有绑定时的首次浏览器继续及新浏览器回访。旧反例的历史来源和结果保留在上节。

在简中「节点」选择原节点并进入管理。缺原凭据 ID 或原公钥指纹的下载失败会显示缺项，可以继续编辑和复核认证。有完整绑定时，保存目标，遇候选先独立核对并确认，再填本次密码，点「复核 SSH 认证」。页面显示已存钥与密码各自的结果。在「组件下载失败后的继续操作」核对目标、信任版本和影响，再次输入当前 root 密码，点「继续下载并安装管理组件」。原 Task 和独立新 Task 均可回看，重开页面显示原操作。已有管理安装并在首次收紧时还原密码的节点继续使用原「继续关闭 SSH 密码登录」入口。

首接事务从当次生成的 SSH 公钥计算 SHA256，并保存同事务生成的 Credential ID。安全字段 `original_key` 从队列到失败、完成或中断保留。`ssh_identity` 仍由已成功的密钥握手产生。恢复使用同一 SQLite、TaskCreator、Dispatcher、ResolveAuth 和现有 EditAuthTester。针对管理页显示的信任版本，复核完成后仅在进程内关联同 Node 的可信快照、凭据版本；一次性状态不含口令。恢复 POST 重新读原结果和当前凭据，匹配原 ID、实际公钥、保存端点及复核的信任版本，同一前项的并发请求返回同一新操作。实际执行前还核端点唯一归属，SSH 在认证与后续命令前复核当前目标和凭据。单一新操作使用原首接的空 Debian 检查、相同 Plan ID 的 BuildBootstrapPlan、ExecutePlan、自下载与已安装保护、公钥安装、独立新连接、密码收紧及还原流程。安装归属取新 Task ID，RetryRoot 为空。参考与直接复用来源见上文「复用、范围与交回」。

在此树运行以下命令；最后一条用本机已安装的 Playwright 模块及配套 Chromium，路径替换为实际值。

```sh
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
go test -mod=readonly -count=1 ./internal/controller/{bootstrap,sshtransport,httpapi/bootstrap,httpapi,nodes}
npm --prefix web ci
npm --prefix web run build
node web/tests/NodesPage.component.test.mjs
XUI_RECOVERY_PLAYWRIGHT=/absolute/path/to/playwright/index.mjs XUI_EDIT_AUTH_PLAYWRIGHT=/absolute/path/to/playwright/index.mjs go test -mod=readonly -count=1 ./internal/controller/app -run '^(TestOnboardingDownloadRecovery|TestLegacyDownloadFailureCredentialBinding|TestOnboardHTTPAdmissionAndOriginalTask|TestPasswordPolicyOriginalReceiptAndConcurrentAdmission|TestEditAuthExistingNode)$'
```

[隔离集成](../../../../internal/controller/app/download_recovery_test.go)使用首接事务生成的专用钥和独立构造的失败历史。正常 Controller 路由、临时 SQLite、回环 SSH 握手、只读命令及安装到临时目录的原公钥均实际运行。[浏览器证明](../../../../web/tests/node-download-recovery.browser.mjs)覆盖旧失败说明、有绑定时分别认证并显式继续、逐项回执及新浏览器用已存钥测试。Go 侧还核了现公钥与原指纹不符、过时凭据或信任、端点多归属、未知及已有安装事实、重复准入、原 Task 与 Credential 整行保全、重开读回及中断定相。该夹具使用合成发行数据、空机观察和安装/健康回执，模拟 sshd 策略变化；正式资产的节点自下载、真实 systemd、两库的原配对和现场回访由 PM 按 #2318 独验。

本任到上述固定代码及证明交直属 PM。下一接续点为 PM00-2318 对固定提交运行独立输入、核第一库缺历史绑定时的实际拒绝和各自管理回访，负责现场与合并。

## 固定集成与 PM 独验

固定实现为 `b0860eee`。PM 用同一首库两项独立输入分别验证缺历史绑定的真实拒绝和有原绑定的真实下载失败。旧操作 `ea229c4a` 通过管理页进入原详情，服务端返回 409，全程无 SSH 和新 Task。新 Node 的 `112d2f7d` 经单独复核后由管理员明确发起 `068f7628`，沿原 Plan 自下载校验、安装后新连接核钥，原密码另连仅获 publickey，新浏览器免输回访。两库配对、旧 Task 和第二库 restored 后的原操作保全。实机用测试镜像和临时映射。[缺绑定的独验](https://github.com/wcyws/xui/issues/2326#issuecomment-7251114235) · [有绑定的独验](https://github.com/wcyws/xui/issues/2326#issuecomment-7251235813)

集成提交 `0bd6ee2f` 的两父为 PM `3fbc7cce` 与 W `b0860eee`。原合同及其单一可选 DTO 原文保留，接入产品代码和测试与 W 逐文件相同。PM 的可执行差异在 Git 归档对 Controller 来源号的替换和 System 包服务的原版本入口。PM 从此提交的 git archive 运行 web/build-production.sh，核了完整来源号，独立复跑本页五项 app 组合、两个 Chromium 入口、NodesPage 和直接 Go 包。真实 Debian 与两库结果沿上方固定实机回执；后续整套固定发行仍归 [#2318](https://github.com/wcyws/xui/issues/2318)。
