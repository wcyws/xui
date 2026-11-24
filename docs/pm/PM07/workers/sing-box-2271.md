# sing-box 首条真实节点应用 #2271

## 用户结果与本任工作区间

用户从可取得的固定包一条命令安装中心。在中文浏览器的空库正常添加凭据和独立节点、核验 SSH、选择并初始化单一 sing-box 服务。为该节点配置普通入站、沿原 Clients 关联身份、显式保存及应用，从任务和节点观察读回同一 Node/revision/真实 Core 版本，并在中心发起一次真实代理检查。交付提供固定包、部署命令、宿主条件、入口和按内核划分的实测覆盖。Xray 已发固定产物及现行流程取 [#2269](https://github.com/wcyws/xui/pull/2269) 和 [固定包](https://github.com/wcyws/xui/releases/tag/controller-2269-zh.1)。[用户原话](../../../archive/2026-11-21_USER_RESUME_AUTONOMY.md#11-月-24-日的探针界面与双内核目标) · [产品合同](../../../core/PRODUCT.md#core-扩展边界) · [正式指派](https://github.com/wcyws/xui/issues/2271#issuecomment-7122125665)

PM07-sing-box-2271 直属 SUPERVISOR，父项 #1403，领域 tracking #7。PM 独占集成文档和 `codex/pm07-sing-box-2271`，产品基线 `57726ead2452287d7986f0bca83c4aec725eb6e0`。首任冻结一个普通输入、当前正确的 provider/consumer、兼容性、独立验证和唯一 Worker，实际推进该切片；以首份真实运行证据和浏览器／节点接续点向直属主管交 checkpoint。准备扩段、发现现有 Xray 行为或 A/B 语义将变、牵涉迁移／同机切换／共享资源、证明超出本段或上下文承压，先沿原链核区间。整项目按 #2271 持续至用户能从固定包自验。资源新建；NAS、gateway、VM23、#2250、两套试用及历史 Role 私有材料均排除。[DELIVERY](../../../core/DELIVERY.md#本任工作区间)

## 冻结的普通配置

选固定官方 Linux sing-box `1.14.4`，源 `c005f35300ce76427dc285481ec5695f5b179cd2`。选一个普通 VLESS TCP 入站，显式带监听 IP、端口和 tag，传输使用现有空参数 RAW，关闭 TLS、flow 和 VLESS Encryption。一个普通 `freedom` typed 出站引用映射为同 tag 的 sing-box `direct`，`route.final` 指向该 tag。身份继续用原 PM04 GlobalClient 的 VLESS UUID 与对该入站的 enabled Binding。`users[].name` 使用同次冻结的现有稳定 stat identity，仅作 native name 与同一成员映射；不作为计量或额度已经接通的证据。至少有一名有效绑定用户。`core.api_address` 保持显式 loopback `host:port`，本片映射到原生 `experimental.clash_api.external_controller`，不新增中心直连或公网管理 API。其他高级 arm、非空 raw patch、Relay、Core/version 不在本普通输入范围，应返回可见的字段错误，不静默丢弃输入。只在新建独立节点上验证；既有已装 Xray 节点的核心替换、多服务并存和切换均待另核。

选 VLESS TCP 是因为它能复用原 typed Draft 和正式身份/绑定，且固定客户端可独立验证。按官方 pinned 配置、CLI 和服务源直接调用发行二进制，复用 XUI SQLite Draft、PM04 冻结、标准 router、Task 与 Bundle。S-UI 前端 `461ec847b354d9c98ba80f2c74adc83eee3abade` 的 `Inbound.vue` 按类型组合 Listen/Users/Transport/TLS；浏览器采用现有中文同组件布局并只呈现所选组合。S-UI server `2404be4a6a4266eb5457c6a5a8e79ae115318a66` 的 `core/inbound_users.go` 使用嵌入内核的原地用户扩展，和 XUI 使用官方未修改二进制的要求不兼容。[官方版本](https://github.com/SagerNet/sing-box/releases/tag/v1.14.4) · [配置字段](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/docs/configuration/inbound/vless.md) · [实际校验入口](https://github.com/SagerNet/sing-box/blob/c005f35300ce76427dc285481ec5695f5b179cd2/cmd/sing-box/cmd_check.go) · [前端参考](https://github.com/alireza0/s-ui-frontend/blob/461ec847b354d9c98ba80f2c74adc83eee3abade/src/layouts/modals/Inbound.vue) · [用户更新参考](https://github.com/alireza0/s-ui/blob/2404be4a6a4266eb5457c6a5a8e79ae115318a66/core/inbound_users.go)

## 唯一在途 Worker #2272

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
| 受控初始化与应用 | PM07/PM03 `POST /bootstrap` → `bootstrap.BuildPlan`／`runManagedBootstrap` → `xnode bootstrap-managed`。现 version pin、`MarshalAgentConfig`、`InstallInitialCore` 与 `RunAgent` 均以 Xray 绑定，选 sing-box 必须接实际下载/摘要/版、单文件 systemd provider 和 Agent canonical config。PM07 `PrepareDeployment`、`BuildMatchedPolicyBundle`、Task/SSH、`xnode deploy apply`/UDS → PM08 `ApplyService.Apply`。共享 Bundle v2 支持 opaque Core JSON；有效配置由生产 `InstallEffectiveConfig` 实际调用候选校验，单独给 `CheckBundleConfig` 新 case 无法接通。 |
| 应用成败和运行事实 | PM07 `successfulReceipt` 要求同 node/revision/core、trusted binary、独立 boot、施限及策略/记录各阶段。PM08/PM09 `RunAgent`、`runtime_confirmation.go`、snapshot/parser 与已保存观察目前取 Xray live provider。接同一 `sing-box.service` 的已加载单配置、进程 PID/boot、正式 binary 和实际加载修订；failed/unknown 依现语义，保存/校验不推进 applied。 |
| 中心代理检查 | PM09 `productionProbeSource` 现依 PM15 export 的已应用身份和 Xray formatter，`ExecuteProxyProbe` 固定 Xray 客户端。sing-box 后续用同次已应用 revision/绑定构建最小 native client、用固定官方版及原 Task/回读验证。保留中心目标及真实 TLS 行为。首场自建 HTTPS 目标只是原生数据路径。 |

现有生产 Push 强制 `BuildMatchedPolicyBundle` 和真实限制执行。PM10/PM08 从匹配策略、本周期 A、最近 B/expiry、真正 Xray 用户/入站施限和复核判定。官方 1.14.4 标准 amd64 发行拒绝启用 `v2ray_api`，实测 Clash `/connections` 取得进程级原始 up/down，无持久稳定用户贡献和施限证明。后续沿原链核能否按同一 A/B 合同复用现有持久累计及真实租户限制 provider，或须主管裁定首条正常应用与暂缺 per-user 能力的准确边界。在真 provider 或明确裁决前，生产 Push 返回不可用。不能沿用空策略、伪造 `Complete`、把进程总量填入用户计量，或把确认降到 PID 即成功。同步 catalogue 的精确受影响合同为 C10-F05/F06、C02-F19/F20、C17-F01 的输入/输出、验证与 owned paths；Push 与后续进程部分只随实际实现更新调用/能力，不预先改已发合同。[A/B 合同](../../../core/PRODUCT.md#两层流量与限制) · [PM10](../../PM10/README.md#当前领域合同) · [PM08](../../PM08/README.md#生产入口与-pm07-消费) · [PM09](../../PM09/README.md#已交管理健康与逐入口真实代理检查-2056)

## 首份原生运行证据

2026-11-24 04:42–04:43 UTC，新建 Debian 12 amd64 QEMU 来宾由 PM07 独立持有，客户与目标使用本次合成输入。`sing-box version` 与 `/proc/626/exe` 同版 1.14.4、固定 upstream commit 和 binary digest。来宾 systemd 运行 PID 626，唯一配置实测 SHA256 `eb75cd55e3729d9c27a82cdd16caade150c4e262b53fbee6fa43e212df8a4b74`。`check` 正例退出 0，监听端口错类型原生拒绝退出 1。宿主固定官方 sing-box 客户端以普通 VLESS TCP 接入，真实 HTTPS 返回 200 和预先固定的 `pm07-2271-cedar-response`，HTTPS 目标只收到一次 GET；更换 UUID 返回 HTTP 000、curl 35。来宾 journal 对同 PID 记录监听、目标和未知 UUID。Loopback Clash `/version` 回 `sing-box 1.14.4`，`/connections` 进程原始上传／下载从 `0/0` 到 `730/2063` 字节，观察时连接已结束。

第一次结果读取在 Clash 输出的空行处失败，保留源输出。仅重读原记录，按实际 JSON 分隔与版本字符串核对，无重复请求。停止两个自建服务后均为 inactive/MainPID 0，来宾关机；虚拟盘、独立配置及取证仍由 PM07 持有。原始记录与 SHA 清单位于 assigned `.local/first-proof/native` 的 `inputs.sha256`、`observations.sha256`、`guest-start.stdout`、`guest-readback.stdout`、`preserved-observation-readback.txt`；凭据不进入 Git。这个校验和读回直接来自官方内核、真实 systemd 和独立请求；当前由实验配置启动，产品浏览器、正常 xnode bootstrap/Apply、XUI 已应用修订和中心检查尚未经过此场。

## 本任接续判断

首任结束条件已满足。主管在同一 #2271/#2273 明确原 PM 有界续任至 #2272 不同输入独验集成、普通中文配置页 Save/原生 Validate/重开读回，以及从空节点正常 Bootstrap 安装官方版、核中心收据和节点真实管理配置。原 PM 持有已冻结的 UUID 来源、配置字节、同版校验器、独立证据和唯一 PR。用新来宾与独立浏览器接续，原生运行、浏览器配置、管理初始化、业务应用各取实际证据。完成浏览器与安装对照或发现最小业务行为冲突即复议。 [主管裁决](https://github.com/wcyws/xui/issues/2271#issuecomment-7122407816) · [本任规则](../../../core/DELIVERY.md#role-的防漂移与交接)

PM 集成的中文配置路径为 `web/src/pages/XrayPage.tsx`、`web/src/features/xray/CoreSettingsForm.tsx`、新增 `web/src/features/xray/SingBoxInboundForm.tsx`，节点入口取 `web/src/features/nodes/NodeOnboarding.tsx`、`NodeList.tsx`。复用原地址、保存、校验、编译及客户端绑定，普通表单只产生 typed Draft。

冷节点只安装无入站的管理配置，沿现 `POST /bootstrap`、CLI、Agent snapshot 与 Task 回执。路径为 `internal/controller/bootstrap/{plan,initial_core,download,verify}.go`、`cmd/xnode/core_bootstrap.go`、`internal/node/install/{agent_config,bootstrap,bootstrap_ownership,templates,xray_unit}.go`、`internal/node/slots/{core_install,initial_core}.go` 与新增 `core_install_singbox.go`、`internal/node/singbox/{assets,runtime}.go`、`internal/node/agent/{config,run}.go` 与新增 `singbox_management.go`、`internal/node/metrics/node_snapshot.go` 和 `internal/node/ipc/telemetry/snapshot_handler.go`。版本和运行从受控 systemd、同一进程原件与只读 loopback `/version` 取值；中心核管理收据中的 binary、两个配置散列、代际与 Agent 实际健康。当前节点无已应用业务修订时保持空，Xray 既有原件、DD、额度和节点确认的业务语义沿现合同。该管理配置未开业务入站，Xray 专用采集与 Apply 不把缺 provider 写成零或成功。节点 CLI 与 Agent 以新精确候选发布经原 GitHub resolver 消费。

## 两内核覆盖与后继

| 能力 | 现有 Xray | sing-box 1.14.4 |
|---|---|---|
| 版本/安装 | 已有固定 26.7.28 与 26.9.9 的支持安装链，#2269 实测前者。 | amd64/arm64 官方 archive 和提取的 binary 已核摘要，amd64 实测实际 `version`；原管理安装/升级未接，arm64 现场未验。 |
| 配置/校验 | 已有中心原生 Xray Draft、两 P0 入站和编译/应用，#2269 实测 VLESS RAW。 | 已核一个普通 VLESS TCP 和 `direct` 原生校验，#2272 接中心草稿与官方校验；路由、DNS、更多协议、传输、TLS 和高级编辑按后继覆盖。 |
| 服务/日志/修订 | 已有 Xray systemd、日志及真实节点确认。 | 新来宾 systemd start/status/stop、journal、精确 PID 与配置散列已核；正常 Agent、Task 和修订未接。 |
| 节点流量 | 已有该 Node A 读取、持久化和展示，#2269 检查实际字节。 | 官方 Clash 总量见首场，PM09/PM10 的采集、周期、展示和传输未接。 |
| 用户身份与额度 | 全局身份/B、Node A、Binding 和 Xray 状态路径已有原合同。 | 能认证正常 VLESS UUID，错误 UUID 已拒绝；中心 Binding 消费依 #2272，用户流量、持久 B 贡献、实际 A/B/expiry 执行待核。 |
| 导出与诊断 | 现有按应用修订的静态导出与中心代理检查，#2269 实测固定 204。 | 原生客户端真实 HTTPS 200 已核，中心任务和同修订导出未接；发行与浏览器验收仍缺。 |
