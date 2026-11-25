# sing-box 首条真实节点应用 #2271

## 用户结果与本任工作区间

用户从可取得的固定包一条命令安装中心。在中文浏览器的空库正常添加凭据和独立节点、核验 SSH、选择并初始化单一 sing-box 服务。为该节点配置普通入站、沿原 Clients 关联身份、显式保存及应用，从任务和节点观察读回同一 Node/revision/真实 Core 版本，并在中心发起一次真实代理检查。交付提供固定包、部署命令、宿主条件、入口和按内核划分的实测覆盖。Xray 已发固定产物及现行流程取 [#2269](https://github.com/wcyws/xui/pull/2269) 和 [固定包](https://github.com/wcyws/xui/releases/tag/controller-2269-zh.1)。[用户原话](../../../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-24-日的探针界面与双内核目标) · [产品合同](../../../core/PRODUCT.md#core-扩展边界) · [正式指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7122125665)

PM07-sing-box-2271 直属 SUPERVISOR，父项 #1403，领域 tracking #7。PM 独占集成文档和 `codex/pm07-sing-box-2271`，产品基线 `57726ead2452287d7986f0bca83c4aec725eb6e0`。首任冻结一个普通输入、当前正确的 provider/consumer、兼容性、独立验证和唯一 Worker，实际推进该切片；以首份真实运行证据和浏览器／节点接续点向直属主管交 checkpoint。准备扩段、发现现有 Xray 行为或 A/B 语义将变、牵涉迁移／同机切换／共享资源、证明超出本段或上下文承压，先沿原链核区间。整项目按 #2271 持续至用户能从固定包自验。资源新建；NAS、gateway、VM23、#2250、两套试用及历史 Role 私有材料均排除。[DELIVERY](../../../core/DELIVERY.md#本任工作区间)

## 冻结的普通配置

以下为原 #2272 首个 RAW 普通输入基线；当前普通 WebSocket path 扩展见 [#2281](#普通-vless-websocket-路径-2281)，gRPC 服务名扩展见 [#2287](#普通-vless-grpc-服务名-2287)，其余边界不变。

选固定官方 Linux sing-box `1.14.4`，源 `c005f35300ce76427dc285481ec5695f5b179cd2`。选一个普通 VLESS TCP 入站，显式带监听 IP、端口和 tag，传输使用现有空参数 RAW，关闭 TLS、flow 和 VLESS Encryption。一个普通 `freedom` typed 出站引用映射为同 tag 的 sing-box `direct`，`route.final` 指向该 tag。身份继续用原 PM04 GlobalClient 的 VLESS UUID 与对该入站的 enabled Binding。`users[].name` 使用同次冻结的现有稳定 stat identity，仅作 native name 与同一成员映射；不作为计量或额度已经接通的证据。至少有一名有效绑定用户。`core.api_address` 保持显式 loopback `host:port`，本片映射到原生 `experimental.clash_api.external_controller`，不新增中心直连或公网管理 API。其他高级 arm、非空 raw patch、Relay、Core/version 不在本普通输入范围，应返回可见的字段错误，不静默丢弃输入。只在新建独立节点上验证；既有已装 Xray 节点的核心替换、多服务并存和切换均待另核。

选 VLESS TCP 是因为它能复用原 typed Draft 和正式身份/绑定，且固定客户端可独立验证。按官方 pinned 配置、CLI 和服务源直接调用发行二进制，复用 XUI SQLite Draft、PM04 冻结、标准 router、Task 与 Bundle。S-UI 前端 `461ec847b354d9c98ba80f2c74adc83eee3abade` 的 `Inbound.vue` 按类型组合 Listen/Users/Transport/TLS；浏览器采用现有中文同组件布局并只呈现所选组合。S-UI server `2404be4a6a4266eb5457c6a5a8e79ae115318a66` 的 `core/inbound_users.go` 使用嵌入内核的原地用户扩展，和 XUI 使用官方未修改二进制的要求不兼容。[官方版本](https://github.com/SagerNet/sing-box/releases/tag/v1.14.4) · [配置字段](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/docs/configuration/inbound/vless.md) · [实际校验入口](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/cmd/sing-box/cmd_check.go) · [前端参考](https://github.com/alireza0/s-ui-frontend/blob/461ec847b354d9c98ba80f2c74adc83eee3abade/src/layouts/modals/Inbound.vue) · [用户更新参考](https://github.com/alireza0/s-ui/blob/2404be4a6a4266eb5457c6a5a8e79ae115318a66/core/inbound_users.go)

## Worker #2272

`W07-sing-box-2272` 直属 PM07-sing-box-2271，在 `/work/xui/.worktrees/w07-sing-box-2272` 的 detached 合同提交开始。正式 Sol 6.2/max、never/full，进程和证据仅用本人 assigned 目录内的新 `.local/`；PM 的独立输入和来宾另持。Worker 本任做到下面正常生产 REST 保存、编译、实际官方校验及可复现入口，首次真实集成后交 checkpoint，完成本结果后向 PM 发 delivered 并自然退出。若需修改已发 Xray、额度或 Node Apply 事实，或材料范围明显扩大，先报准确调用点和影响。 [Worker 任务](https://github.com/wcyws/xui/issues/2272) · [回执与报告](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告)

### 可验收结果与文件

1. `PATCH /api/v1/nodes/{id}/draft` 沿原服务保存。POST `.../draft/compile` 固定同库 Draft、Bindings、Clients，复用 `readPreviewSnapshot`、`buildInput` 和可用的 typed `BuildNodeIR`。按明确 Core 派发至薄 sing-box renderer，产出同次 native JSON、tag/member/trace、Core 与 1.14.4。保原 Xray 编译产物及 API。编译纯读、无 SSH。修改 `internal/controller/drafts/frozen_compilation.go`，新增 `internal/controller/drafts/singbox.go`、`internal/xraymodel/compiler/singbox.go`；仅如必要复用 `internal/xraymodel/compiler/local_api.go` 的 loopback 地址判断。
2. `/draft/validate` 对已保存 sing-box 普通值用相同冻结及渲染，从生产装配调用固定官方 binary `version` 和 `check --disable-color -c stdin`，输入原渲染 bytes。读端通过当前 API finding/envelope 区分原生拒绝及校验器不可用，证据保退出事实，调用对外不泄露原始配置或密钥。既有 Xray 验证继续原 IR 校验。允许 `internal/controller/drafts/validate.go`、`internal/controller/app/controller.go` 和新增 `internal/controller/drafts/singbox_check.go`。
3. 此提交无 sing-box 正式 Apply provider。`internal/controller/deployment/push.go` 中普通新 Core 计划须在创建 revision、读取额度或创建 Task 前明确返回 unavailable。继续复用原 REST、原 Draft 表和现有 envelope；不增加接口或应用状态。生产路由集成证明可增 `internal/controller/app/draft_singbox_test.go`，沿 `draft_compile_test.go` 的实际 BuildController/BuildRouter/SQLite 及身份路径；允许 `internal/xraymodel/compiler/singbox_test.go` 提供该 renderer 的必要定向证据。
4. 官方 amd64 校验器与 Xray 原客户端一同从原生产构建入口获取。发行 tar SHA256 `699a1b510aa4396b2176d32d1181920399ebf1e267835da6f3b598d0f7c24968`；解出 binary SHA256 `1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a`。路径 `/usr/local/lib/xui/sing-box`。允许修改 `tools/release/controller/build-artifacts.sh`、`Dockerfile`、`.dockerignore`、`tools/release/controller/package.sh`、`tools/release/controller/THIRD_PARTY.md`，新增 `tools/release/controller/LICENSE.sing-box`。复用原打包和来源说明，提供未修改官方 binary 的 GPL-3.0-or-later 许可及准确对应源；实际发布由 PM 处理。

Worker 交固定提交及实际启动／构建调用的最小可复查材料。正例经生产路由 Save→同库重读→Compile→官方 Validate 给出真实 `1.14.4` 与退出，按派前输入核 native 字段和稳定 ID；用不支持的字段拒绝并证明应用、任务、修订无新增。验证官方实际拒绝时使用独立已校验对象或直接运行 checker，不藉由向生产路由注入测试配置绕过冻结。核已有生产 Xray Save/Compile/Validate 定向回归。PM 在不同输入上复核同路径且至少实际消费用于 Node 的编译字节。文档、产品分支、Catalog field/edge 与新业务裁决归 PM。Worker 允许的 tracked 写入以本节精确路径为准；发现新的必要文件或消费者先给 PM 实际原因。

## 生产 provider 与后继接续

| 管理动作 | 已核直接路径和后续接点 |
|---|---|
| 中心选择节点与配置 | PM16 现 `NodeOnboarding.tsx`／`XrayPage.tsx`／`CoreSettingsForm.tsx` 和现有 REST client，复用表单、节点选择、Draft 保存/验证/编译。中文表单仅在真实提供方接通对应按钮；`#2272` 后先接普通配置，同一浏览器从 Save 能看出已保存、校验与应用各自事实。 |
| 保存与修订编译 | PM17 `PatchService`／`PreviewService.CompileFrozen`、同库 PM04 `ListBindingsByNodeTx/GetTx` → PM06 `BuildNodeIR`／目标 renderer → 同一冻结对象。直接消费者含预览、Diff、Revision、Push、静态导出及 Relay。Xray 编译器仍只收其固定目标；Relay 含正式 relay projection 时拒绝 sing-box；Xray 静态导出仍只从其 `settings.clients/users` 解释历史源。 |
| 受控初始化与应用 | PM07/PM03 `POST /bootstrap` → `bootstrap.BuildBootstrapPlan`／`runManagedBootstrap` → `xnode bootstrap-managed` 已接 sing-box 下载、摘要、官方校验、单文件 systemd 和 Agent 基础管理。PM07 `PrepareFrozenDeployment` → `BuildMatchedPolicyBundle`、Task/SSH、`xnode deploy apply`/UDS → PM08 `ApplyService.Apply` 仍待完成 sing-box 应用。Bundle v2 能运输 opaque JSON，生效配置和实际校验须在生产 `InstallEffectiveConfig` 路径接入。 |
| 应用成败和运行事实 | PM07 `successfulReceipt` 要求同 node/revision/core、可信 binary、独立 boot、施限及策略/记录各阶段。sing-box 已在 Node `deploy.apply` 独占段消费当前策略、冻结候选、实际 official check 及管理运行前后同代校验。真实业务配置、限制和运行修订仍需在既有确认窗口取得。failed/unknown 依现语义，保存/校验不推进 applied。 |
| 中心代理检查 | PM09 `productionProbeSource` 现依 PM15 export 的已应用身份和 Xray formatter，`ExecuteProxyProbe` 固定 Xray 客户端。sing-box 后续用同次已应用 revision/绑定构建最小 native client、用固定官方版及原 Task/回读验证。保留中心目标及真实 TLS 行为。首场自建 HTTPS 目标只是原生数据路径。 |

现有 Push 要求 `BuildMatchedPolicyBundle` 和真实限制执行。PM10/PM08 以匹配策略、本周期 A、最近 B/expiry、实际认证和可复核的施限为输入。标准 amd64 1.14.4 拒绝启用 `v2ray_api`。同一官方包支持本机 `type: api`，以下实测确定连接观察、持久来源与内核执行的边界。当前生产 Push 仍在创建 revision 前返回 503。[A/B 合同](../../../core/PRODUCT.md#两层流量与限制) · [PM10](../../PM10/README.md#当前领域合同) · [PM08](../../PM08/README.md#生产入口与-pm07-消费) · [PM09](../../PM09/README.md#已交管理健康与逐入口真实代理检查-2056)

## 首份原生运行证据

2026-11-24 04:42–04:43 UTC，新建 Debian 12 amd64 QEMU 来宾由 PM07 独立持有，客户与目标使用本次合成输入。`sing-box version` 与 `/proc/626/exe` 同版 1.14.4、固定 upstream commit 和 binary digest。来宾 systemd 运行 PID 626，唯一配置实测 SHA256 `eb75cd55e3729d9c27a82cdd16caade150c4e262b53fbee6fa43e212df8a4b74`。`check` 正例退出 0，监听端口错类型原生拒绝退出 1。宿主固定官方 sing-box 客户端以普通 VLESS TCP 接入，真实 HTTPS 返回 200 和预先固定的 `pm07-2271-cedar-response`，HTTPS 目标只收到一次 GET；更换 UUID 返回 HTTP 000、curl 35。来宾 journal 对同 PID 记录监听、目标和未知 UUID。Loopback Clash `/version` 回 `sing-box 1.14.4`，`/connections` 进程原始上传／下载从 `0/0` 到 `730/2063` 字节，观察时连接已结束。

第一次结果读取在 Clash 输出的空行处失败，保留源输出。仅重读原记录，按实际 JSON 分隔与版本字符串核对，无重复请求。停止两个自建服务后均为 inactive/MainPID 0，来宾关机；虚拟盘、独立配置及取证仍由 PM07 持有。原始记录与 SHA 清单位于 assigned `.local/first-proof/native` 的 `inputs.sha256`、`observations.sha256`、`guest-start.stdout`、`guest-readback.stdout`、`preserved-observation-readback.txt`；凭据不进入 Git。这个校验和读回直接来自官方内核、真实 systemd 和独立请求；当前由实验配置启动，产品浏览器、正常 xnode bootstrap/Apply、XUI 已应用修订和中心检查尚未经过此场。

## 本任接续判断

首任结束条件已满足。主管在同一 #2271/#2273 明确原 PM 有界续任至 #2272 不同输入独验集成、普通中文配置页 Save/原生 Validate/重开读回，以及从空节点正常 Bootstrap 安装官方版、核中心收据和节点真实管理配置。原 PM 持有已冻结的 UUID 来源、配置字节、同版校验器、独立证据和唯一 PR。用新来宾与独立浏览器接续，原生运行、浏览器配置、管理初始化、业务应用各取实际证据。完成浏览器与安装对照或发现最小业务行为冲突即复议。 [主管裁决](https://github.com/wcyws/xui/issues/2271#issuecomment-7122407816) · [本任规则](../../../core/DELIVERY.md#role-的防漂移与交接)

PM 集成的中文配置路径为 `web/src/pages/XrayPage.tsx`、`web/src/features/xray/CoreSettingsForm.tsx`、`web/src/features/xray/SingBoxInboundForm.tsx`，节点入口取 `web/src/features/nodes/NodeOnboarding.tsx`、`NodeList.tsx` 和 DTO `web/src/api/types.ts`。公共入口与用词同步到 `web/src/AppShell.tsx`、`ClientsPage.tsx`、`DeploymentsPage.tsx` 及直接受影响的两份既有测试。复用原地址、保存、校验、编译及客户端绑定，普通表单只产生 typed Draft。

冷节点只安装无入站的管理配置，沿现 `POST /bootstrap`、CLI、Agent snapshot 与 Task 回执。路径为 `internal/controller/bootstrap/{plan,initial_core,download,verify}.go`、`cmd/xnode/core_bootstrap.go`、`internal/node/install/{agent_config,bootstrap,bootstrap_ownership,templates,xray_unit}.go`、`internal/node/slots/{core_install,initial_core,core_install_singbox}.go`、`internal/node/singbox/{assets,management_config,runtime}.go`、`internal/node/agent/{config,config_test,run,singbox_management}.go`、`internal/node/metrics/node_snapshot.go` 和 `internal/node/ipc/telemetry/snapshot_handler.go`。现有 `internal/controller/telemetry/management_health.go` 消费真实管理健康。版本和运行从受控 systemd、同一进程原件与只读 loopback `/version` 取值；中心核管理收据中的 binary、两个配置散列、代际与 Agent 实际健康。当前节点无已应用业务修订时回读为空。该管理配置未开业务入站，未装配的计量来源显示不可用。节点 CLI 与 Agent 以精确候选发布经原 GitHub resolver 消费。

## 中文中心与冷节点验证

1. 从空中心 SQLite 的嵌入中文页面新建合成凭据与节点，SSH 测试通过。只提交一次正常 Bootstrap，浏览器原 Task `f8ca3aab131952ffe87fee6f6803b985`（Node `bac46c98f6c03631b74c93faaf13d758`）为 succeeded/completed，已核 [节点候选 v0.1.7-pm07.1](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.1) 的两架构 CLI、Agent、manifest 与清单。节点源码 `c9dd55bdfe0c76e295d39be897fd0a1ef69cafd7`，公共 metadata `66541eee0c220265d177dff8e150e09d573bc7bc`。
2. 独立 SSH 对照实际 systemd sing-box PID 784、Agent PID 824、Core 代际 `784:119265`、原生 1.14.4/官方源 commit、运行 exe 摘要、管理配置 `a33954e3d8aca0461f9d90b6b33a558a9dbdbe3f607db164ae98941d386e8cf0` 与 canonical Agent SHA。fresh CLI 请求 ID 与原 Task 不同，读取事实一致，实际管理配置无业务入站，runtime revision 仍空，traffic unavailable。
3. 首接 W #2272 交付 `fadefb88e6bf825cf21b85cc000152e5151d633a`。在集成头 `acef8af3` 从生产构建取官方校验器和嵌入 SPA，独立运行为私有 chroot 中非 root 进程。PM 封存不同的端口、tags、身份与 UUID，通过中文页面保存草稿 v2，走已有 Clients 绑定，再点官方校验和编译。完整 native inbound、direct、route、loopback 及实际姓名/UUID 与独立输入一致。将该 JSON 交同 Node 官方 checker 退出 0；Push 返回 503，运行修订与 Task 数不变。同 SQLite/key 新 PID、新浏览器上下文回读完整 v2 及再一次校验成功，无 Save。随后独立非空 raw patch 负例 Compile 400、Validate 找到 `raw_patch.value`，revision/Task/绑定及 B usage 原值保持；通过显式保存恢复测试草稿 v4 并再次通过。
4. 初次浏览器脚本 selector 过宽或过严，分别停在 Bootstrap 提交前与草稿写入前。保留错误，继续原节点与已确认未执行的动作，实际只执行一次 Bootstrap 和一次普通表单 Save。正式 Docker 中心固定包仍待实际从交付命令验收。原 `XrayPage.component.test.mjs` 在 57726ead 基线即存在断言失败，三项旧 bootstrap SSH fixture 在同基线亦失败；相关 Go 定向和生产浏览器事实另存。

原始证据在 PM assigned `.local/console-proof/`，入口为 `initial-db/bootstrap-final.json`、`node/fresh-readback.txt`、`draft-evidence/events-console.json`、`events-reopen.json`、`negative-control.json` 和 `checkpoint.sha256`。浏览器重启前后的 PID 及读回独立记录。证据是管理初始化与中心草稿结果。

## 本机计量来源与施限取证区间

5324 到达中文中心和冷初始化的结束条件。SUPERVISOR 在同一 #2271 和 #2273 明确原 PM 有界续任，使用已核固定 binary、原独立节点、已封存的成员映射和同库观测，避免重做正常安装链。核 `SubscribeConnections` 的事件用户归属、关闭重读、同代重连和换代，分别判断 Node A 的入站/出站计量、持久 B 贡献及实际禁用、额度和到期执行能依赖哪些官方接口。测试使用独立身份和只绑定来宾 loopback 的临时配置，保留正常初始化文件和已有 Test Task。到首份能区分现行合同可实现部分与具体缺口的独立证据即复议。官方资产、所选身份/协议、两层额度或严格 Apply 回执需要改变时，先交直接影响。 [主管裁决](https://github.com/wcyws/xui/issues/2271#issuecomment-7123153011)

### 官方 1.14.4 独立现场

- 在原独立 Debian 12 amd64 节点使用已安装的同摘要官方 1.14.4。临时 server、两个官方客户端、本机 gRPC 与 HTTP 目标均绑定来宾 loopback。固定 `SubscribeConnections` 取得两名独立 VLESS 认证用户名、同一个入站、direct 出站及不同连接 ID 和字节。活跃时两次订阅 `reset=true` 读回相同连接，关闭重连仍取回早期四条完整记录。保原新建节点的管理 PID、Agent PID、两份配置与 Node DB SHA，临时进程结束后逐项一致。 [原生连接事件](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/daemon/started_service.go#L794-L907) · [VLESS 用户来源](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/protocol/vless/inbound.go#L170-L209)
- **Node A**。停订阅期间发送 1004 条已验证实际 HTTP 200 的短连接，同一实例 Clash 与 `SubscribeStatus` 读取聚合上下行由 `244/11387` 增至 `57472/150943`。连接窗口已只剩 36 条，聚合仍保留先前字节。Node 现行 `CollectTrafficOnce` 需要映射的入站收发总和及映射的出站收发总和两条独立 lane，再计算 max/sum/outbound-only。Clash 和 `SubscribeStatus` 只有 tracker 的收发量，`outbound` 是逐连接选路标签。同一流量如何按这两个独立业务口径记账，仍缺一对可恢复来源。试验未将一个总量写成两条 lane。新进程重开后 raw 归零。 [已有 Node collector](../../../../internal/node/traffic/collect_once.go) · [上游总量](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/common/trafficcontrol/manager.go#L89-L151)
- **用户 B**。用现场真实快照及封存的 native name→稳定 ClientID，离线复用原 `CounterRepo`、`SnapshotTraffic` 和 `IngestClientContributions`，在独立 Node/Controller SQLite 取得两名用户累计上下行 `123/7302` 与 `121/4085`。活跃、关闭两个重复快照均零新增，重新打开两个库读回一致。该实验对同一代窗口中完整捕获的样本成立。停订阅期间短连接经过后，先前两条 cedar 明细在 reset 快照均消失。进程 1685→2805 后连明细和聚合都从空开始。官方窗口最大 1000 条且内存清理可更早移除，队列满丢事件，协议无游标、确认、连续序号或持久重放。重复不重扣可沿原后端实现，未采集连接的真实用户归属无法从余下的总量恢复。 [Node 快照](../../../../internal/node/traffic/snapshot.go) · [中心水位](../../../../internal/controller/store/traffic/contributions.go) · [官方事件协议](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/daemon/started_service.proto#L156-L203) · [队列丢弃](https://github.com/SagerNet/sing/blob/5dc452e537bf75c5c51c54c8c4a4be1d19d85c4f/common/observable/subscriber.go#L14-L24)
- **实际施限**。`CloseConnection` 真实断开了一条收到响应前缀的活跃连接，原 UUID 随后仍能完成新 HTTP 请求，未知 ID 亦返回 success。另以既有 `EvaluateAllPolicies` 计算测试输入，将决定投影到临时原生有效文件并官方 check、SIGHUP，禁用、收到 B 耗尽以及本地 expiry 后均实测限一名用户，另一名仍返回 200。过期时刻已到而尚未重建前，被测身份仍可访问。A 用量达到测试阈值时，去掉业务入站后两名都拒绝，本机 gRPC 管理仍报实版。每次 SIGHUP 保 PID 与 `/proc` start ticks，重建 API `GetStartedAt`；该值可用来识别同 PID 实例换代，现有运行确认仍需匹配 revision、配置、代际和实际施限。测试输入是隔离的 A/B/expiry provider 样本，未接受生产 Apply 或写入原账本。纯过滤和重建可独立推进，生产 Provider 必须在既有串行 owner 内处理最后采集、校验、失败/恢复和真实结果。 [原限制判定](../../../../internal/node/quota/evaluate_all_policies.go) · [官方关闭 RPC](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/daemon/started_service.go#L1088-L1102) · [原生 reload](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/cmd/sing-box/cmd_run.go#L187-L222)

原始证据位于 assigned `.local/accounting-proof/` 的 `checkpoint.sha256`。核心读回为 `evidence/{attribution-loss,durable-ledger-replay,generation-a,generation-b,result}.json`、各限制阶段请求及 `target-hits.log`。首次运行在来宾 `/run` 的 `noexec` 阻止辅助查询，发生在任何业务请求之前，保全 `pre-observation/` 后从同来宾私有可执行路径复跑，未重作已通过的产品链。

### 固定官方发行的计量依赖 5415

按 [5415 主管区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7152798307)，复核**当前未修改官方发行仍无满足现行合同的可恢复入站、出站和稳定用户累计源**。GitHub [正式 v1.14.4](https://github.com/SagerNet/sing-box/releases/tag/v1.14.4)（421998786，`c005f353`）仍为 2026-11-25 核对时 latest stable。实际核该发行的 Linux amd64/arm64 native（资产 669526810/669527019）、musl（669526765/669527008）及另两份 glibc（669526714/669526952）：归档摘要均与官方相等，解出的四个现用程序与[唯一清单](../../../../internal/contracts/coreversions/versions.json)的程序摘要相等。六份程序的 Go build metadata 均为该上游 commit、未修改且没有 `with_v2ray_api`。glibc 仅替代资产静态核查，不加入 XUI 支持目录；arm64 未运行。原标准包官方 check 拒绝该 API（exit 1）保持。

- [StatsService](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/experimental/v2rayapi/stats.go#L35-L92) 源码具备独立 tag/user 的累计上下行，非 reset QueryStats 可读、关闭连接不删计数；同一 Box 实例内可跨采集断开，未提供跨实例重建持久化。[构建 stub](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/include/v2rayapi_stub.go)、[默认 tags](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/release/DEFAULT_BUILD_TAGS) 与[发行构建](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/.github/workflows/build.yml#L222-L320)相符。官方 DEB/RPM 等包取同一矩阵中的程序，Docker 同样使用默认 tags。最新 testing `6c65b2e6` 的对应 StatsService、tracker/manager 与连接协议未变，默认 tags 同样无此项，不能替代正式发行。
- Clash `/connections` 和 daemon `SubscribeStatus` 都读取 [Manager.Total](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/common/trafficcontrol/manager.go#L89-L151)，仅实例上传/下载。前述 1004 条实际成功请求、余 36 条关闭明细和两条较早用户连接丢失已重新核原 27 项封存文件，全匹配；未重复请求或重跑失败。连接事件可短窗重读，淘汰后的 tag/user 无法从总量补回。官方 [SSM API](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/service/ssmapi/server.go#L63-L85) 仅能在 managed Shadowsocks 入站内取该源；[power report](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/service/powerreport/traffic.go) 的 outbound/endpoint/DNS 诊断量也没有普通 VLESS 的入站与用户累计。实例观察仍沿 #2279，不写为 A/B。
- 成熟参考实读：S-UI 现 main 与原选 `2404be4a` 相同，依赖 1.14.4 源码模块但[自建 Box 注册 SessionTracker](https://github.com/alireza0/s-ui/blob/2404be4a6a4266eb5457c6a5a8e79ae115318a66/core/box.go#L466-L467)，[三 maps / GetStats](https://github.com/alireza0/s-ui/blob/2404be4a6a4266eb5457c6a5a8e79ae115318a66/core/tracker_session.go#L102-L218) 在实际路由连接内计量，[SaveStats](https://github.com/alireza0/s-ui/blob/2404be4a6a4266eb5457c6a5a8e79ae115318a66/service/stats.go) 每轮 reset/drain、事务入库，失败待写量在内存。V2bX `71277de6` [替换 sing-box module](https://github.com/wyx2685/V2bX/blob/71277de69efbbc86c23ad8ae02b68efd174e5756/go.mod#L333)，[HookServer](https://github.com/wyx2685/V2bX/blob/71277de69efbbc86c23ad8ae02b68efd174e5756/core/sing/hook.go) 嵌入路由按入站与用户计数，[周期读并 reset 后上报](https://github.com/wyx2685/V2bX/blob/71277de69efbbc86c23ad8ae02b68efd174e5756/node/user.go#L10-L22)。两者不是可直接调用的官方独立 binary 数据源。Xboard `d826a3b3` [接收用户数据](https://github.com/cedar2025/Xboard/blob/d826a3b32f73bde24acce2a3ab033c6538ce121d/app/Services/ServerService.php#L124-L143) 后 [TrafficFetchJob](https://github.com/cedar2025/Xboard/blob/d826a3b32f73bde24acce2a3ab033c6538ce121d/app/Jobs/TrafficFetchJob.php#L32-L49) 增账；它是下游参考，不能补缺源。未移植这些异构实现。

现 [CollectTrafficOnce](../../../../internal/node/traffic/collect_once.go) 的 provider 需同一实际代际前后核对、`QueryStats("",false)` 与稳定用户/入站/出站三 maps 的原方向计数；Node A 将映射入站各方向和与映射出站各方向和分别持久化，再取既定 `max_in_out`、`sum_in_out`、`outbound_only`，B 仍消费原 [SnapshotTraffic](../../../../internal/node/traffic/snapshot.go) 与中心 [watermarks](../../../../internal/controller/store/traffic/contributions.go)。旧证明基线 `bd676ba` 至本次核验头 `fe7bc897` 此账本链无差异。编译器已用原稳定身份作为 native VLESS name；无需另造身份、从聚合推算归属。将来若有合规 StatsService 发行，原 raw/parser/账本可复用；其 gRPC service name 不同于 Xray，现 sing-box API 地址为 Clash HTTP，还需核正确入口及同 PID 重建的实例代际，再亲验两个用户、分组及断采恢复。这是条件性接续点，不是已集成结果。当前 [sing-box Agent](../../../../internal/node/agent/singbox_management.go) 的持久 traffic 仍 unavailable，[正式 Push](../../../../internal/controller/deployment/push.go) 仍在创建 revision 前拒绝。

保持官方发行及 A/B 合同则保上述真实管理范围，等待合规的上游能力、可由主管安排其他独立工作；若要求立即完成正式两层计量，需决定是否允许改变官方发行来源/构建（上游 StatsService 为直接候选，仍要实证）或明确改变用户的计量和限制承诺。后者会失去既定 A 独立口径及 B 断采补账/准确施限。不得用复制实例总量、短窗估算或修改用户身份替代。此区间无 Core、计量算法、施限或 Push 代码变更、无新节点现场；取舍交直属。

## Node 正常入口的有效配置检查

续任经 `sup5297-pm07-current-xray-5326` 明确，范围到原 Node 独占部署入口首次消费 sing-box 有效配置、官方 check 和可复核的 Node 读回。双内核持续升级已采用主线 `c2cf42d2`／[#2276](https://github.com/wcyws/xui/pull/2276)，本分支合入 `af3611b1`。独立 Xray 26.11.9 落 #2275／#2277，唯一 Worker 持共享版本目录、包装和 UI 改动，PM 保持本片 Node 专属写入。 [直属指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7123579955) · [Xray 冻结合约](https://github.com/wcyws/xui/pull/2277)

`cmd/xnode/deploy.go` → 原 `deployment.NewApplyHandler` → 同一 `deploy.ApplyService` 互斥和临时收到的 Bundle → 实际 Node 元数据校验、同库 `ResolveEligibility` 和 `EvaluateAllPolicies`。`internal/node/deploy/singbox_effective_config.go` 将唯一 VLESS 入站、原 `name/uuid` 和独立出站及管理地址与当前 Plan 匹配，只保计划允许的原 credentials。`singbox_candidate.go` 对该精确候选调用 Node 上的固定官方 binary；收据带实际退出、候选、版本和 binary 摘要。前后独立读取同一 `sing-box.service` 的 boot、当前配置摘要和真实管理健康。可靠采集仍缺时，候选可获得真实 `check-config`，更换、施限和提交停在 `accounting`，整体 `failed/unknown`，`runningRevisionId` 空，`Complete=false`。中心 Push 继续在创建 revision 和 Task 前返回 503。 [Node Apply 合同](../../PM08/README.md#同次-bundle-成功链)

在原冷节点短暂以同 systemd/DB/config 换入这次固定 Agent，真实原 `xnode deploy apply` 读取两名合成身份的普通 VLESS Bundle。正例 `pm07-2271-candidate-one` 的 `check-config` 为 native 0，候选 SHA256 `eaca21e63e34e987964c22caf1ef7d08d24239428101ad763f19c076eb84aae7` 与独立过滤期望相同，`apply-config` 明确 skipped。错误端口输入得到 native 1，错 Node 在 target 拒绝。四次 fresh snapshot 读回同一 Core boot `784:119265`、管理配置 SHA 和空业务修订，原 DB、配置和监听相等。结束后恢复原 Agent bytes，systemd 已 active。完整 CLI/NDJSON、独立期望与 SHA 在 `.local/singbox-apply-proof/checkpoint.sha256`。本段提供正常入口的候选与当前实例确认。上一段 native 重建时的真实施限继续使用原独立证据。

相邻官方预发布 `1.15.0-alpha.13` 的独立 amd64 archive、实际 version `824dbcfb` 及同候选官方 `check` 退出 0 已核，未运行该版业务、未登记支持或改变任一正在运行的版本。 [官方相邻发行](https://github.com/SagerNet/sing-box/releases/tag/v1.15.0-alpha.13)

## 普通 sing-box 客户端导出

本段由 #2271 原位续任。延续同中心 SQLite、原 sing-box VLESS TCP 监听和合成绑定身份，验证当前版本草稿的客户端下载及最近已应用来源的真实返回。#2275 持有版本目录、包装、探针执行器和 Core UI。本段复用原静态导出格式，产品改动收敛到 `internal/controller/export/`。 [直属指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7124013511)

中文客户端页先读取身份及节点绑定，再打开“导出静态链接”。在“已保存草稿（未应用）”和“Xray 客户端 JSON”下填写入站的对外地址、端口及本地 SOCKS 端口，预览后下载。原 `POST /api/v1/subscriptions/export` 根据所选 Frozen 的 `InboundBindings`、`ClientIdentities` 和 native `listen_port/users[].name/uuid` 找对应入站及唯一成员。普通无 TLS VLESS TCP 用原渲染得到 raw、Base64、Xray 客户端 JSON，沿原当前 Binding、中心 A/B 和节点观察判断。业务连接实际应用仍依赖同 Node 的真实修订。 [API 合同](../../../catalog/API_COMMANDS.md#c02-f55-静态文件native-json与多client-zip197819821984198621712208221122142222222622282230)

在原 Node `bac46c98f6c03631b74c93faaf13d758` 上，两名独立输入先经原中文身份、Binding 和额度 B 保存，随后分别下载草稿 v4 对应同一 `inbound-1` 的两个文件。每份只含所选身份的认证，响应的文件内容与浏览器下载字节相等。两行显示“尚未应用”。静态导出前后，Draft 与 Task 列表逐项相等。各自改选最近已应用版本，返回 HTTP 200 的 blocked 行、`no_applied_revision` 和空附件。运行总览显式发起原探针，原 Task `a4dd291821e2d293108e9d337027ff42` failed，实际代理结果 unavailable、`no_applied_revision`、空修订。

在同一独立 Debian 12 amd64 来宾中，仅从实际编译的服务配置移除实验管理监听，另启官方 sing-box 1.14.4。使用浏览器原样下载的两份配置和固定官方 Xray 26.7.28 客户端，每份经自己的 SOCKS 和同一 VLESS 入站得到 HTTP 200，响应字节等于预封存标记。测试监听已退出，受管服务仍为 boot `784:119265`，受管配置摘要相同。该现场核验导出文件及普通 VLESS 互通。中心的应用/代理业务修订仍为空。证据在 assigned `.local/singbox-export-proof/checkpoint.sha256`，公开材料仅保 ID、结果和摘要。

## 共享版本目录与 Alpine 运行底座

采用主线 `c4aa7470` 的用户要求。共享的 `internal/contracts/coreversions/versions.json` 记录两种官方来源和用途。Debian 节点安装按所选内核及架构读普通资产。中心探针取 Xray 26.11.9。中心 sing-box 校验按 `config_checker` 取官方 1.14.4 musl 静态二进制，先核摘要和版本，再对本次实际编译配置执行 `check`。产品构建使用本次解析的官方 Alpine 3.24.4 index 摘要，独立 Debian 节点的运行组件继续按其既有用途安装。完整镜像和整套中文 UI 须在用户固定包验收后报交付。 [用户裁决](https://github.com/wcyws/xui/pull/2278) · [Alpine 兼容证明](https://github.com/wcyws/xui/issues/2271#issuecomment-7134076873)

## 同一 Alpine 中心的固定管理候选

[#2273](https://github.com/wcyws/xui/pull/2273) 已集成含 #2277 的 main。共用版本目录和原公开组件 resolver 精确配对 Xray 26.11.9／.3 与 sing-box 1.14.4／.4，保留历史 .2／.1 的同 Node、同 Task、同 Plan 明确失败重试。Xray 26.7.28 管理初始化与 DD 26.9.9 原入口仍受原合同约束。新增候选复用同一组件验证、官方发布及 Alpine 构建，不编译 Core。 [固定候选](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.1) · [Node 组件 .4](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.4)

原 .1 在两个独立新 Debian 12 amd64 节点的任务均于 Core 启动确认返回 unknown。官方 1.14.4 已运行，Agent 未启动。现场同代完整 Observe 用 5 秒预算时超时，另一次用 25 秒预算，实际 4.517 秒取得进程、回环 API、版本与摘要。保留两个原 Task 及现场，未重放或改写其结果。 [原失败与定向取证](https://github.com/wcyws/xui/issues/2271#issuecomment-7140886932)

XUI Node .4 执行一次 systemd 启动，先有界读取轻量 Probe，再用独立有界观察核实际进程、官方二进制、配置、回环 API 和版本，留作后续同代对照。Agent 健康和新鲜快照、最终 boot 比对及官方摘要仍由生产入口严格核对。产品源于 `beab5a4b`。用 GitHub 原资产在独立 Docker 容器与空中心库打开正常中文页面，真实 SSH 及一次显式初始化，任务 `ef85d72d35770d3ebf1e598a019883e6` 为 succeeded/completed。浏览器重开该任务，独立节点读取另一请求的 Agent 健康和快照，与 receipt 同代，两个 systemd 单元均零重启。 [续任及成功条件](https://github.com/wcyws/xui/issues/2271#issuecomment-7140907829) · [安装和现场范围](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.1)

前一固定候选已验同组 Xray .3 冷初始化，以及普通 sing-box 草稿保存、官方校验、所选身份下载和实际 Push 503。新候选确认相同 Xray 配对和官方字节，复用未受启动修正影响的结果。现场为 Debian 12 amd64，arm64 仅核组件资产和原官方 Core。正式 Xray 发行继续提供 #2277 已验的应用、计量和代理检查。 [Xray 用户入口](https://github.com/wcyws/xui/releases/tag/controller-2277-alpine.2)

### 从中心核对内核版本

打开「节点工作区」，在「节点接入」选择管理节点及「内核类型」，点击「刷新官方版本」。该区同时列出官方仓库、发行时间、正式／预发布标记、目录支持标记和本次读取时间。对照「项目已验证版本」与「初始化管理环境」的内核和组件配对。当前 sing-box 初始化配对为 1.14.4／`v0.1.7-pm07.5`，Xray 新版为 26.11.9／`v0.1.7-pm07.3`。旧 Xray 目标沿其原用途显示。从同一 sing-box 节点行打开「更多操作 → 详情」，核「采样时运行版本」「节点采样（UTC）」以及中心接收时间。超过现有时效的记录按历史观察读。需要回看初始化时，在「任务记录」打开原任务，按任务时间与回执核对。 [版本清单](../../../../internal/contracts/coreversions/versions.json) · [本段决定](https://github.com/wcyws/xui/issues/2271#issuecomment-7142585536)

### 从中心读代理内核服务日志

在「系统维护」选择已保存管理节点，在「代理内核服务日志」选择实际所需的内核并点击「读取服务日志」。`GET /api/v1/nodes/{id}/system/core-logs?core=sing-box` 同样支持 `core=xray`；选择分别映射唯一固定的 `sing-box.service`、`xray.service`。Controller 的 `CoreServiceLogReader` 直接消费原 `systemops.CommandRunner` 和共享认证 SSH，以 `journalctl -u <固定单元> -n 50 --no-pager --utc -o short-iso-precise` 读取所选节点；响应为 `node_id/core/unit/read_at/content`，节点原生日志时间和中心读取 UTC 分别展示。保留远端真实退出与无日志结果，读取失败不显示上次结果为本次。无需升级 Node 组件，不创建命令 Task、不会重启、保存或应用配置，不改变正式 Push、A/B 或运行修订；普通任务日志继续用原 Task 路径。P0 Node 本机 `ReadRecentLogs` 不改。[5402 区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7150242964)

复用原 XUI 认证 SSH、系统维护节点选择及固定单元的原生 journal 读取。已登记 3x-ui `2730e4d0` 的 [GetLogs](https://github.com/MHSanaei/3x-ui/blob/2730e4d0/internal/web/service/server.go) 和 [LogModal](https://github.com/MHSanaei/3x-ui/blob/2730e4d0/frontend/src/pages/index/LogModal.tsx) 采用固定服务、有限行数和手动刷新；上游 `05e8f172` 的同函数已核，沿 XUI 现请求 context 与 SSH cancellation，不引入本机 `x-ui` 面板日志、过滤和自动刷新。sing-box 固定单元取 [官方 1.14.4 配置](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/release/config/sing-box.service) 和 XUI `internal/node/singbox/assets.go`，不是 Task stdout。固定 .3 独立浏览器只能查通用命令及 Task；本段只接该远端日志读路径。

固定 Alpine 候选 `controller-2273-dual-core.4` 源 `3d7249084df05dc01fd1d80aa7d55533ab52a25a`，已发布安装资产 789810917（93,613,296 B），SHA256 `c85b4a4703f6bfdc307222b53093ee1c663048e71d756d9101a5d1f8a895d088`，镜像 `sha256:2abd7a3da13da700cced5bf44ae46e2ce251fffc82abe0340e60d2fb4a267acd`。从该包实际载入隔离中心库副本，选择独立 Debian 12 amd64 节点 `10c8834ce78294ac8cbf326855d0541e`，页面唯一日志面板返回 HTTP 200、`sing-box.service` 的 13 条（1766 B）。日志起止 UTC 为 `2026-11-24T19:38:37.093748+0000` 至 `2026-11-24T19:39:44.170647+0000`，中心读时刻 `2026-11-25T02:56:39.913435391Z`；节点独立前后查询、REST 原文及 DOM 逐字相等（SHA256 `94be6e49d5f473ea79482d4d30f84a1abe9f577b6f377430b72505e4b0e38620`）。旧初始化 Task `c996d48366e499d719af59a7dd939380` 仍为唯一任务，浏览器业务写为 0，官方 1.14.4 Core（PID 669）与 Agent（PID 705）均 active、零重启。新 Xray 单元选择经定向 HTTP 测试；本段不重新验收远端 Xray 现场。 [固定安装包与一条部署命令](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.4)

## 从中心显式安装官方内核版本

按 [5406 直属决定](https://github.com/wcyws/xui/issues/2271#issuecomment-7151611687)，在中文「内核配置」选定当前节点与 sing-box，展开「内核版本」，从项目支持的目标选择 1.14.4，核对后显式确认安装。取消不提交任务；接受后可从「打开原安装任务」或任务记录重读同一 ID。Task 中 `outcome=installed/installed=true` 表示新发布官方文件，`reused/false` 为可信同版复用；两者均不代表运行版本改变。节点最近保存观察显示采样时的实际内核版本，非安装收据推导的运行状态。局部目标选择、草稿保存和业务应用仍分别独立，正式 sing-box Push 保持原 503。本段固定候选及原 Task 的独立对照如下；新装与同版复用是分别观察的两种结果。

沿 [#2165](normal-core-update.md#http-task-node-安装) 与 #2275，只将现有 `POST /api/v1/nodes/{id}/core/install` 的 core selector 与版本绑定：原严格 `{version}` body 不变，缺 selector 为 Xray，`?core=sing-box` 对应 1.14.4 裸值或 v-tag。`internal/contracts/coreversions/install_plan.go` 复用唯一清单，sing-box private plan 显式 `core_type` 进入 PlanID，Xray 原字节及 ID 保持；过滤中心专用 musl，Node 仍只按其 native amd64/arm64 下载。复用 C18-F03/F04、原 `node.core.install` Task/Feedback、认证 SSH、`xnode core install --json`、UDS、`slots.InstallCore` 的 `installSingBox` → `publishCore`；固定 archive digest 后验 candidate binary digest 及官方实际 `version`。路径为 `/opt/xui/cores/sing-box/1.14.4/sing-box`，同值复用、异值拒绝，不 Stop/Bind/改配置/修订/流量限制，不引入第二安装状态源。Node CLI/Agent 的新配对为 `v0.1.7-pm07.7`；原 .5/.6 可按各自既有 retry 计划保留、正常已在用服务不暗中替换。原失败及 unknown 规则不变。

固定 [官方 tag](https://github.com/SagerNet/sing-box/releases/tag/v1.14.4) 的实际 release 421998786、commit `c005f35300ce76427dc285481ec5695f5b179cd2` 和两个 native archive 摘要已与唯一清单核对；[官方 version 命令](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/cmd/sing-box/cmd_version.go) 第一行与现 `singbox.VerifyVersion` 直接匹配。面板复用原 `CoreVersionPanel`、官方版本选择、原 Task 链接及 .3 已有版号观察，不派生“当前运行”或修改上游。

### 固定候选与实际安装收据

[controller-2273-dual-core.5](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.5)，Alpine 3.24.4 / Linux amd64，固定产品源 `c71dec65709e8374673db64ee56186e75e7e12c4`，release 457623806、安装资产 789981400（71,859,515 B）、SHA256 `8ff7e583fa7a4bc7d41cebe7df33df028be6106a067dba5d9e249f5e6dce4480`，实际加载镜像 `sha256:0e327668e33f99bdde8a139352da1f7f6e36b5bd81f8c6c9de9f5ffe30f25be8`。发布后重新下载的安装包、源码及 SHA256SUMS 均与亲验同字节。Node [v0.1.7-pm07.7](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.7) 源同版，公开 metadata `beceffcb5ef9c1bfdb498abf738de8a25eedda73`，两架构四程序及清单、manifest 已核；运行现场为 Debian 12 amd64。

| 正常显式安装动作 | 同一 Task 及独立真实结果 |
|---|---|
| 新装，前一未发布 `e50a0007` / Node .6 | 独立已接入 Node `ada264724f336f80bc6defa3fad56e93`，为取得此前无目标文件的管理节点，通过现有公共 Bootstrap 入口准备单 Xray 26.7.28/.6；原准备 Task `6c15150bf42448301fcf5aa1af8b05ea` succeeded。浏览器安装 `040bf101a8638766fd53b649410d43dc` succeeded/complete，`installed=true`。实际新写入官方程序 81,416,421 B（路径如下）；Xray PID 557、Agent PID 591、实际配置、运行摘要及重启数不变，sing-box 服务未运行。中心随后 `2026-11-25T03:41:08.427981539Z` 观察 Xray 26.7.28，PID 同为 557。 |
| 可信同版复用，本固定 `c71dec65` / Node .7 | 另一个独立 Node `edd6e3f94a9b8904b687fc23c4ea28dc` 从正常中文中心完成 .7 及官方 1.14.4 初始化（原 Task `d41ebfc08e0859636eb73bb68bc3d694` succeeded/completed）。再从原内核版本面板显式安装，Task `fbf14a260a0889d54f7c710eb67bfaab` succeeded/complete，`outcome=reused/installed=false`。已有官方文件 inode、大小、mtime、SHA 均与安装前相同；sing-box PID 555、Agent PID 599、配置与重启数原样；节点采样 `2026-11-25T04:04:55.762161056Z`、中心接收 `2026-11-25T04:04:56.219333181Z` 的实际运行版为 1.14.4。 |

两场均确认前 Cancel 零 POST、正常浏览器仅一次该节点安装 POST，原 Task 展开 / 跳转实际重读，已保存 Draft 与应用状态未改。实际文件 `/opt/xui/cores/sing-box/1.14.4/sing-box` SHA256 `1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a`，官方版本/源码提交由程序 `version` 输出独立核对。前一 .6 sing-box 管理节点 Task `c6c8233535efc05330ecfe8eb271439b` 明确 failed/install/core_receipt_invalid、SSH exit1；独立无安装计划 UDS 诊断返回 `node.ipc_command_not_found`，原进程/文件未变。`RunAgent` 的 sing-box 独立注册表此前未接入现有 `core.install` 处理器；最终只补此注册、固定 .7 配对及对应测试/文档，原新装的中心/CLI/Xray Agent 安装主链未变，前一新装证据按原源码复用，不冒报本固定包重新执行新装。原失败和旧版本资产保留，不重放、不覆盖运行中二进制。

公开 HTTP 正例 RED→GREEN（新装、复用、错内核 receipt）、真实 sing-box Agent UDS RED→GREEN、原 Xray PlanID/Task、Bootstrap 现 .7 与历史 retry、组件/REST 定向/TS 及生产嵌入构建通过。宽 REST 的 GET draft signal 断言和 XrayPage 的 invalid core 表单断言在原 `bda7f8fa` 基线独立复现相同失败，未扩展本任务修复。现有旧 Node CLI/Agent 并不随 Core 安装自动升级；.7 新配对支持本入口，旧用户现场的组件更新须沿原独立合同处理。无 Core 新增支持版本、无正式运行升级或业务 Apply 证明。

## 普通 VLESS WebSocket 路径 #2281

固定中文管理候选 [`controller-2273-dual-core.6`](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.6) 源 `eb74c142a5f74529cee241ab5530e45e5856e27a`，在原 [#2273](https://github.com/wcyws/xui/pull/2273) 集成 [#2281](https://github.com/wcyws/xui/issues/2281) 的独立结果。固定 1.14.4、普通无 TLS VLESS、一个 Freedom→direct、原 GlobalClient/Binding/stable name/UUID 和管理回环地址保持。原 [5420 指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7153355201) 与 [精确冻结](https://github.com/wcyws/xui/issues/2271#issuecomment-7153527921)。

在中文「内核配置」选择已保存节点与 sing-box，在普通 VLESS 的「传输方式」选择 RAW（TCP，原行为）或 WebSocket。WebSocket 初值为 `/`，填写以 / 开头的普通 literal 路径，例如 `/ws`，点「更新本地草稿」及「保存草稿」，重开原值；在「客户端」关联入站身份后校验、编译。当前只支持 typed `transport.Kind=ws / WS.Path`，没有 Host、Headers、PROXY、heartbeat、query/fragment/early-data、需二次解释的 URL 编码、TLS、flow、encryption 或其他 active transport。高级非支持输入保留在草稿，配置校验/编译返回字段错误；不会自动改路径或切成 RAW。保存不应用。

`SingBoxInboundForm` 复用原 typed form 与 appendInbound/appendOutbound；已保存 `checkSingBoxDraft` 检查 matching arm，plain path 的 URL.Path 和 RequestURI 均须保持原值；原 `BuildNodeIR` 与 `CompileSingBox` 只在 WS 的 native inbound 增 `transport:{"type":"ws","path":...}`。RAW 无此字段；users/name/UUID、direct、route.final 与管理地址沿原。原 `ValidateDraft` 按固定 1.14.4 官方 binary 与同份编译 bytes 作原生 check。Clients saved_draft 沿同 Frozen 的 native inbound/member，原 C24 Raw/Base64 URI 生成 `type=ws&path=...`，原 `xrayClientParameters` 消费同参数得到 `network=ws/wsSettings.path` 和所选 UUID。未支持的 native transport 无附件、不降级 RAW；历史/资格/applied 语义未变。参考是官方 [字段](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/docs/configuration/shared/v2ray-transport.md#websocket)、[server](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/transport/v2raywebsocket/server.go) 精确 URL.Path 与 request target，以及 S-UI 固定且当时最新 `461ec847` 的 [Transport.vue](https://github.com/alireza0/s-ui-frontend/blob/461ec847b354d9c98ba80f2c74adc83eee3abade/src/components/Transport.vue)、[WebSocket.vue](https://github.com/alireza0/s-ui-frontend/blob/461ec847b354d9c98ba80f2c74adc83eee3abade/src/components/transports/WebSocket.vue) 按 transport type 显示 path、初值 /；实际直接复用 XUI typed、冻结、原生 checker 和 URI→JSON 投影，不移植额外 S-UI 高级字段。

PM 独立在空私有中心库用正常中文页面创建合成节点元数据、保存草稿 v2 和两名合成身份/Binding。路径 `/pm5420-pine/canopy` 与 Worker 输入不同。实际 Controller PID 670483、670632 的同库/密钥、新浏览器上下文读回同一 Draft、inbound 和 path；两次实际生产 Validate 均 HTTP 200/valid=true。编译的实际 REST native JSON 469 B，前后逐字相等，SHA256 `d62e1ba5e495c42ce9a7952b69b1084b284326f756d4df19046c75b6cb6182b5`，含两名 stable users、direct/route 与同路径，固定官方 1.14.4 checker 两次 exit 0。正常 Clients 选择同 v2 的一个身份，实际三次浏览器预览和分别下载：原始链接 170 B、Base64 228 B、Xray JSON 622 B，各自响应与下载逐字相等、同一个 UUID 和 path，Base64 解码等 raw，Xray 26.11.9 官方 client config `run -test` exit 0。UI 明示尚未应用，重开及校验/下载没有新的 Save、Task 或 Push。 [脱敏验证及中文截图](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.6)

Worker 原固定提交 eb74c142 的真实生产 router/SQLite、React form 输入、RAW→WS 保存读回、RAW 和 WS 同份原编译 bytes 官方 check、原三格式、Xray 定向回归和不支持输入保留/无附件均核。原较广 XrayPage 默认与 COMBINATION_ONLY 两项旧基线失败均在本次冻结前真实重现，未扩展修复或报告完整矩阵全通过。Worker 环境原生产固定校验器路径缺失 503；PM 本候选的实际生产 checker 前后已成功。首次 PM 本地额外降 UID 的 503 是 .5 原 checker mode0700 与默认 root 镜像的差异；以原镜像用户重开同数据及密钥，无额外保存，原反证保留。

.6 的 Docker 安装包源自同固定 .5 的四个无变化官方 Alpine runtime layers（基础、官方 Xray/sing-box 程序及文档、workdir）；标准 go-containerregistry 仅替换重新生产构建的 Controller 层，最终实际 archive 完整 readback 校验成功。上述 WS 与客户端下载独验使用同一最终 archive 提取的私有 Alpine rootfs，按原默认镜像用户在本地运行，测试进程已停止。此证据不替代 Docker 浏览器实测，也不重做 WS 与下载。

**固定 .6 Docker 部署（5429）**：复用已发布并核验的资产 790245915（80,482,513 B，SHA256 `0acb67900806944f622fe196f327d864fd8364100f65af44854a79fc1b3a4216`），从本人环境转入获准 NAS 的 XUI 自有 test 目录，传输后准确校验，使用原包未修改的 `install.sh`（安装命令本次只执行本地已取得的包，未在 NAS 复制 GitHub 登录）。宿主 Linux amd64 Docker 29.6.2，安装前同名容器、镜像 tag／ID、端口 18032 和目标目录均空缺。2026-11-25 06:05:07–06:05:10 UTC 实际 docker load、run、安装器 exit 0；镜像 `xui-controller:pm07-ws-eb74c142`／`sha256:1b9152bdc6df7193daa0ceb22b926e2362849b2de2e694bf0694225e2370f11c`，容器 `d4cce922bdb27825a5e9ce9bff29dfd0d4daf00a88485d76012633794ae935eb` running、restart=0、Alpine 3.24.4、默认 bridge、非 privileged。入口为宿主 `http://127.0.0.1:18032/nodes`，实际 HTML 200、lang=zh-CN；同一容器节点、节点管理卡、SSH 凭据及任务四个列表 HTTP 200/ok=true/data=[]。

发行说明的 SSH 本地转发实际返回 `administratively prohibited`，客户端 HTTP 000/连接重置，NAS 未有可用本机浏览器；因此这个 Docker 环境尚未打开真实浏览器节点页，不能用宿主 HTTP／旧 rootfs UI 代替。保留本次自有运行容器与专属目录 `/volume2/docker/test/xui-pm07-5429`（数据及只读挂载的独立新密钥），远端临时传包目录及本地转发均已释放；不调整 NAS SSH、网络或宿主权限，不扩大绑定，不用两台受保管 VM、gateway 或两试用。可在获准的有浏览器入口的现有 Docker 环境取同一安装包继续验证，不需重建包。实际操作与反证取 assigned `.local/docker-5429/deployment-evidence.md`。[原 5429 指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7154290359)

本段未进行新节点／SSH 初始化、systemd/Core 服务、正式业务应用或代理。原正式 Push 503、A/B、官方来源与 Node .7 组件不变，用户长期目标未完成。

## xnode-3 独立管理冷初始化

在新授权测试节点 `xnode-3`（Debian 12 amd64）上，固定 [中文双核候选 .6](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.6) 的五个原镜像层在私有 Alpine 3.24.4 根目录正常运行嵌入 SPA；这是独立中心和真实远端节点，不是新增 Docker 部署现场。依原产品页面从空库添加凭据及节点，显式 SSH 四项成功，选择官方 sing-box 1.14.4／`v0.1.7-pm07.7`，正常一次初始化。任务 `507287e9d5852ae19bbe5f1f3cdd99f3` 实际 `succeeded/completed`，管理安装完成（非业务应用），浏览器、独立 GET 和退出库同号同值。新 Node `bff961930a0c4004a7124577796aa94f`；独立严格 SSH 和新 CLI health/snapshot 核同一 Node/实际 Core boot `580:244614`、Core PID580、Agent PID608、各零重启、官方程序及两配置摘要与实际 receipt 一致；管理配置无业务入站，运行修订仍空。节点详情读实版 1.14.4、实例上传/下载 0/0，持续 A/B 来源仍不可用。Dashboard 管理卡此轮为 unavailable：原健康无错，但同次来宾采样 UTC 领先中心接收约42.221ms，原 future-time guard 不保存 ready；不从 Task 成功推断独立仪表盘状态。中心正常停止并保全同库与密钥（受限），来宾已验管理服务继续，strict SSH 及原 boot/PID 保持，PM 归还现场窗口。此前 VM22 Docker 浏览器日志与 NAS 回环分别按原证据复用。 [本场独立证明与保全](https://github.com/wcyws/xui/issues/2271#issuecomment-7157940246) · [原草稿 PR](https://github.com/wcyws/xui/pull/2273#issuecomment-7157953420)

## 普通 VLESS gRPC 服务名 #2287

固定中文管理候选 [controller-2273-dual-core.7](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.7)，源 `b12af2e5200a18e277c9e7b18614db671f9a8c81`，原唯一 [#2273](https://github.com/wcyws/xui/pull/2273) 集成 [#2287](https://github.com/wcyws/xui/issues/2287) 固定实现 `2cc1b634`。保固定官方 sing-box 1.14.4、普通无 TLS/flow/encryption VLESS、一 Freedom→direct、原身份/绑定和管理地址。内核配置的普通 VLESS 传输可显式选 gRPC，填写「gRPC 服务名」，更新本地草稿、保存并重开。仅匹配 `Kind=grpc / GRPC.ServiceName`，原字符串（含空串）无 trim 或默认名；其余七个 gRPC 字段须中性零值，非中性/不匹配 arm 返回原字段错误并保保存输入。原普通 RAW/WS、其他配置和值、未提交切换的输入均保留；明确选择另一普通传输并更新才切单 matching arm，不借切换丢高级值。原 `checkSingBoxInbound` 核 matching arm 后沿同次 `BuildNodeIR` 与 `CompileSingBox` 只在 native gRPC inbound 增 `transport:{"type":"grpc","service_name":...}`。沿生产 Validate 的固定官方 checker，不变更共享 typed carrier、route、schema 或 Node。原三种客户端下载对 native gRPC 明示 unsupported/no artifact，不降 RAW；Node 正式 Push503、A/B、官方来源及应用边界不变。

固定官方 [1.14.4 V2RayGRPCOptions](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/option/v2ray_transport.go) 及 [lite server](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/transport/v2raygrpclite/server.go)、[client](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/transport/v2raygrpclite/client.go) 原 service name 消费；上游 6c65b2e6 的相关字段一致。注册 [S-UI gRPC.vue](https://github.com/alireza0/s-ui-frontend/blob/461ec847b354d9c98ba80f2c74adc83eee3abade/src/components/transports/gRPC.vue) 按种类直接绑定 service_name；复用 XUI typed GRPC、已验表单、保存/冻结/渲染/checker，不移植异构高级控制或扩导出。Worker 固定提交实际 React→生产 router/SQLite 同库保存重读、RAW/WS/非空与空字符串 native bytes 官方 check、七字段及不匹配 arm 保值拒绝、gRPC 三格式无附件、Push503/Xray 定向证据通过；其 checkout 固定生产 checker 路径缺失的 503 正例保留，PM 以最终镜像实际生产 Validate 补证。较广 XrayPage focused TypeError 冻结基线亦复现，未扩修。

PM 从同最终镜像的私有 Alpine 3.24.4 嵌入中文 UI，以不同合成节点和两名身份建立 RAW v2，改为 gRPC v3 `PM5450.Pine-service_7`；新 Controller PID 781685→782148、同 DB/key、新 browser 正常重开，编辑保存 `PM5450.Cedar-service_8` 为 v4，再重开同名。保存仅所选传输/服务名变化，其他 Document/同两个绑定及 direct、未应用事实保持。实际三次生产 Validate HTTP200、valid=true，实际 REST native RAW（419B）、gRPC v3（486B）、v4（487B）逐份固定 1.14.4 check exit0；v4 SHA256 `5f5c66cd086e50a38cdceae2072ef5cbba37f34a6cadeaa61a4e2a77b5c859d9`。原截图在编译清掉校验区后超时（已成功编辑/Validate/Compile），随后新浏览器仅同 v4 pure Validate 补截图，无新 Save 或 Push。退出库 v4、两绑定、零任务/修订；同库/密钥保全。实际 [发行脱敏材料](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.7)。

固定安装物仍用原 .6 的四个不变 runtime layers、原 installer/官方程序及许可，只替换新生产 Controller 层。实际发布 release 457883668；安装资产 790878406（80,490,547 B，SHA256 `fdd682e0adca6f751764a8d2eb39c69abea24d0164dd661943d1dd1e4fa09fbc`），tag exact source；发行后重新下载全部六资产与亲验原件逐字相等，公开安装命令和截图见固定发行。候选实际独验使用这一最终 archive 提取的私有 Alpine rootfs、默认镜像用户，不冒新 Docker load/run、真实节点运行、施限或代理。原 .6 的 VM22 真 Docker 与 xnode-3 独立管理证据分列，已纳管 xnode-3 归主管、本段纯合成不触现场。正式业务链仍未闭合。

## 两内核覆盖与后继

| 能力 | 现有 Xray | sing-box 1.14.4 |
|---|---|---|
| 版本/安装 | 已发固定 26.7.28。#2277 的普通 Debian 12 amd64 节点从 26.7.28 显式安装/应用到 26.11.9 已独验。26.9.9 现有安装链与有限兼容实测保持。公开 .3 的 26.11.9 冷初始化与 Alpine 固定包已验。 | amd64/arm64 archive 和 binary 摘要已核；原 .4、.5 管理初始化证据保持。现 .7 管理初始化及固定中心 .5 同版可信复用已独验；固定 .6 提取中心从空中文库在独立 xnode-3 再次完成 .7／1.14.4 真实纳管，前一候选的新装官方文件、运行不变按原版保留。旧组件不暗中升级；arm64 现场、新版本运行升级仍待。 |
| 配置/校验 | 已有中心原生 Xray Draft、两 P0 入站和编译/应用，#2269 实测 VLESS RAW。 | 原中文普通 VLESS RAW（TCP）与 direct 保存、绑定、校验、编译和重开实测保持；.6 普通 WebSocket path、.7 普通 gRPC 服务名，均独验中文页面保存、重开、原生编译与固定官方 1.14.4 校验。其他传输、原生路由、DNS、TLS 待接。 |
| 服务/日志/修订 | 已有 Xray systemd、本机日志 reader 及真实节点确认。.4 的 `xray.service` 中心只读入口定向 HTTP 通过，未重做 Xray 现场。 | systemd、Agent、初始化 Task 与实际 PID/配置已核。.4 正常中文系统维护已独验所选远端 `sing-box.service` 原生日志及 UTC。Node Apply 独占入口已验同策略过滤候选的原生 checker 和当前管理代际。业务运行修订、正式施限与恢复仍待。 |
| 节点流量 | 已有该 Node A 读取、持久化和展示，#2269 检查实际字节。 | .5 的节点列表和详情已验官方实例上传、下载和节点采样 UTC。5415 六份官方程序与接口的核查确认未取得现行两独立 lane 的可恢复来源，持久 A 周期及生产采集未接。 |
| 用户身份与额度 | 全局身份/B、Node A、Binding 和 Xray 状态路径已有原合同。 | 中心 Binding、官方认证和连接用户归属已验。原账本能按稳定身份消费完整捕获的样本，连接淘汰后不能恢复遗漏用户量；官方可用源不满足 B。独立有效配置已证限制实际生效，生产 A/B/expiry 执行仍未接。 |
| 导出与诊断 | #2269 已发。#2277 独立普通 VLESS 的同修订中心真实 HTTPS 204 已核，实际探针 Xray 26.11.9，Alpine 固定包已发布。 | 原普通 VLESS RAW 两成员的下载及独立旧现场 HTTP 200 保持。.6 的 WS saved_draft 同一所选成员三种浏览器实际下载、path、官方 Xray 26.11.9 客户端配置 check 通过；未运行 WS 代理。普通 gRPC .7 已可编译校验，原三格式下载仍明确 unsupported、无附件。无 applied 修订时，原客户端页与中心探针给出实况，正式同修订代理仍待。 |

正式业务闭环仍依赖 Node 独占 owner 下可恢复的入站与出站 A、按稳定身份的 B 和同修订实际施限确认。[5415 核查](#固定官方发行的计量依赖-5415)已确定当前官方未修改发行的具体缺口及可选来源/业务取舍；保持当前口径和来源时不得开放正式 Push。由直属决定后继来源与独立可推进管理动作、所需工作区间；如改变官方来源或 A/B 行为须先取得裁决。之后按实际来源验证正常显式 Push、运行修订、中心固定请求及用户可取得的固定包。Xray 26.11.9 的安装、显式应用、中心探针和打包证据沿 #2275/#2277。 [应用合同](../../../core/PRODUCT.md#中心保存与节点应用) · [Xray 候选](https://github.com/wcyws/xui/pull/2277)

## 实例上传下载 #2279

从 [固定 Alpine 候选](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.2) 进入「节点工作区」，sing-box 节点的列表用量和「更多操作 → 详情」均显示内核实例上传、下载字节和节点采样 UTC。两处也显示原中心接收 UTC。超过 90 秒保原历史观察提示。旧 sing-box 快照显示尚未采集，读取失败显示采集失败，官方成功返回 0 时显示两个 0 B。Xray 沿已有观察。 [直属区间](https://github.com/wcyws/xui/issues/2271#issuecomment-7141582782)

.5 生产 Agent 从已配置的 Clash 回环 `/connections` 读取官方 1.14.4 的 `uploadTotal`、`downloadTotal`，在有效响应后记节点 UTC，并复核进程标识。实例数据随独立 `snapshot.xui/v1` 段进入原 SSH/CLI、中心保存和 `GET /api/v1/nodes/{id}`，以十进制字符串准确返回两个 64 位值。NodeID 在原保存与读回目标核对。连接明细留在节点，进程标识仅在内部观察。同 PID 的实例重建也可从零开始，页面按采样绝对值显示。持久节点 A、用户 B 与业务 Apply 继续沿各自现有入口。 [命令与详情 wire](../../../catalog/API_COMMANDS.md#node-最近完整观察-get-与生产采集-2011)

本次产品源 `7fc78a073d3eae319f8728f94ab47228c1dac9b2`，继承 [#2279](https://github.com/wcyws/xui/issues/2279) 的唯一实现 `5c4e7595`。定向复用封存两组 `244/11387`、`57472/150943`，另核真零、大整数、旧缺段、段失败、历史、错目标和两处页面。PM 用与发布后逐字相同的发行资产装入独立容器，在空 Debian 12 amd64 节点经正常中文浏览器完成管理初始化，任务 `c996d48366e499d719af59a7dd939380`。实际官方 1.14.4 和 Node .5 的二进制摘要、进程 `669:168435` 与健康、快照均独立核对。 [Node .5](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.5) · [固定发行和 SHA256](https://github.com/wcyws/xui/releases/tag/controller-2273-dual-core.2)

在同一来宾临时加载经官方校验的仅回环测试配置，独立 HTTP 200 请求取得官方上传 `11025 B`、下载 `47928 B`，原生窗口首尾值一致。中心保存的同一观察 `xnode-1795549174278336851`、详情 REST、两处浏览器所见相符，节点采样为 `2026-11-24T19:39:40.04707664Z`，中心接收为 `2026-11-24T19:39:40.652140386Z`。随后原管理配置恢复，同 PID、配置摘要和 Agent 均完成核对，中心读回真实 0／0。现场管理配置无业务入站或已应用修订。正式 Push 503 沿已验证的同代码，实例流量观察不进入 A/B。 [原管理与 Push 结果](https://github.com/wcyws/xui/issues/2271#issuecomment-7141243383)
