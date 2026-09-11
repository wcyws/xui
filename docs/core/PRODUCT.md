# XUI 产品基线

本文件是 current 规范化产品合同，所有 Role 以此判断产品行为。`docs/source/planning_v2.0/` 只保留旧
规划中仍有查阅价值的产品与函数细节；与本文件冲突时，不得用旧 source 覆盖 current 裁决。

## 产品定义

XUI/XPanel 是部署在 NAS 或 Linux Docker 中的局域网中心管理器，通过 SSH/SFTP 管理通常不超过 5 台 Debian 12/13 Xray 节点。

- Controller：Web UI、配置 Draft/Template、Xray Compiler、Task、SSH/SFTP、部署和状态查看。
- Node：`xray`、`xnode-agent`、`xnode` CLI、本地 SQLite、systemd/ACME/apt/DD adapters。
- Controller 主动连接 Node；Node 不主动回连，不提供公网 HTTP 管理 API。
- Controller 离线后，Node 必须继续运行 Xray，并独立完成流量、配额、到期、证书续签、重启恢复和 Active Slot 保持。

## Controller 运行与交付裁决

- HTTP 与 HTTPS 独立启用：允许只启用一个或同时启用，但至少启用一个；默认 HTTP `80` 开、HTTPS
  `443` 关。
- Controller HTTP/API/SPA 可在 polling/telemetry 等非关键后台组件缺失、初始化失败或尚未实现时启动；
  相关状态必须真实显示 unavailable/not-ready，不得使用 mock/no-op/fake 数据冒充可用。
- `SecretCodec` 密钥必须可通过持久化文件和/或环境变量跨容器 rebuild 复用；缺失或无效必须失败，不得
  静默生成或替换。正式 P0 不得使用 `PlainCodec` 持久化 secret。环境变量
  `XUI_CONTROLLER_SECRET_KEY` 优先于 `XUI_CONTROLLER_SECRET_KEY_FILE`/JSON `secret_codec.key_file`，
  文件默认 `/run/secrets/xui-controller-secret-key`；内容使用严格 RFC 4648 padded Base64，解码后必须恰为
  32 bytes。环境值不允许空白，文件只允许一个末尾 LF 或 CRLF。
- 生产 SPA 编译时嵌入 Controller executable，运行时不依赖单独部署的 `web/dist`。
- Controller HTTPS 使用显式 PEM certificate/private-key 文件，分别由 JSON
  `https.certificate_file`/`https.private_key_file` 或环境变量
  `XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE`/`XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE` 提供；HTTPS 启用时必须
  同时存在且匹配，否则启动失败。不得生成或信任 fake certificate，也不隐式消费 Node ACME/证书自治。

## Task 列表 API ownership

- Task 历史列表通过 PM00 owning 的通用 Task-list HTTP API 对外提供，Dashboard 和后续其他页面复用该接口；
  不为 Dashboard 另建一套 recent-tasks 专用 endpoint。
- 通用 API 消费既有 C06-F09/C01-F34 列表链和 C28-F04 的最近任务截取能力；PM16 `C29-F17 TasksPage()`
  通过独立 `/tasks` 页面固定请求 `GET /api/v1/tasks?limit=20`，不把通用 Task 历史混入 Deployments。
- 主列表按 wire 原值展示 `kind`、`node_id`（`null` 显示 `—`）、`status`、`phase`、`progress` 原始整数、
  `updated_at`、`created_at` 和 `id`；详情抽屉展示完整九字段，`payload` 只作为 opaque JSON 展示。
- 不从 Task wire 合成 `target`/`global`、百分比、phases、logs 或 `canceled`。首版没有分页器；未来真实分页
  必须先由后端新增 `items` 加 `cursor`/`has_more` 合同，前端不得从固定 20 条结果伪造分页。
- C28-F01/C02-F58 继续只提供 persisted Snapshot readiness summary，不加入 Task 数据。

### Dashboard persisted Snapshot readiness

- `ready` 只表示至少一个已配置节点的全部必需 persisted Snapshot 都存在、仍新鲜且明确为 online/ready。
- 全部必需节点都有 fresh Snapshot 时，任一节点明确 offline/not-ready 则返回 `not_ready`。
- 没有配置节点、没有任何可信 Snapshot、任一必需节点缺少或快照过期/不完整、provider/read-model 失败、
  或无法证明 provenance/freshness 时返回 `unavailable`；不得用空聚合、缓存占位或 fake success 冒充
  `ready`。该不完整/不可信判断优先于其余节点的 online/offline 状态。
- `source.observed_at` 使用参与本次可信聚合的最早观测时间，`generated_at` 是本次 summary 生成时间。
- 首个实现复用 PM09 `C01-F35 SnapshotRepo.UpsertLatest` 与 `C01-F36 SnapshotRepo.GetLatest`；`C28-F01`
  只做 readiness 聚合，PM00 production composition 注入 concrete reader，C29-F01 只消费 C02-F58 HTTP API。

## Node 修改合同

- `C03-F02 UpdateNode(nodeID, patch)` 只修改 patch 中明确出现的 persisted Node 字段；未出现的字段保持不变。
  空 patch 不是成功 no-op，必须返回 invalid input。当前 persisted Node 字段为
  `Alias`、`Host`、`SSHPort`、`CredentialID`；`NodeUsageMode` 属于独立 `TrafficPolicy`，不得混入 Node patch。
- 只有 `Host`、`SSHPort` 或 `CredentialID` 实际变化时才清理该 Node 的旧 pooled SSH connection；仅修改
  `Alias` 不关闭 SSH。清理是为了让下一次节点操作按新的连接资料重连，不表示永久断开该 Node。
- repository 更新成功后即以持久化结果为准。随后旧连接清理失败时仍返回保存成功，不回滚、不把请求报告为
  保存失败；只记录可观测 warning。旧连接必须先从 pool 移除，不能因底层 close 失败重新进入 cache。
- `C02-F11 HandleUpdateNode(w,r)` 的 PATCH request body 固定只接受 `alias`、`host`、`ssh_port`、
  `credential_id`，不为 `name`、`address`、`server`、`port`、`server_port`、`credential` 或 `apiToken`
  增加别名。字段缺失表示不修改；明确出现的 JSON `null` 是 invalid input，不能当作字段缺失。unknown fields
  沿用 C02-F02 接受策略，unknown-only 最终为空 patch；JSON 类型错误由 decoder 拒绝；合法类型但非法值由
  完整 Node repository validation 拒绝，HTTP 层不重复校验。字段命名保持本项目 Node read wire、前端 DTO、
  持久层与 UpdateNode patch 一致；Xray/sing-box 的代理地址字段以及其他面板的 Agent/API 连接字段不是同一
  业务语义，不得套用。主源核验见 [`NODE_UPDATE_FIELD_RESEARCH.md`](NODE_UPDATE_FIELD_RESEARCH.md)。

## P0 功能

1. 完整 Xray Draft：Inbound、Outbound、Client、Transport、Security、Advanced Stream、Certificate、Slot；Traffic Policy/Binding 是独立状态，不属于 Draft。
2. Protocol / Transport / Security 分层；VLESS Encryption 属于协议配置。
3. P0 Inbound 仅包含 VLESS、Hysteria2；严格按原始 v2.0 快速上线，不在当前阶段扩张其他复杂协议。
4. Outbound：Freedom、VLESS、Hysteria2、WireGuard/WARP、SOCKS5、HTTP、Blackhole。
5. Transport：RAW、XHTTP、WebSocket、gRPC、Hysteria Transport。
   gRPC 的 typed 配置完整覆盖 pinned Xray-core `v26.7.28@5ca6f4b7` 八字段：`serviceName`、`authority`、
   `multiMode`、`idle_timeout`、`health_check_timeout`、`permit_without_stream`、`initial_windows_size`、
   `user_agent`；不缩减为三字段，也不使用 Raw passthrough。
6. Security：None、TLS、REALITY；覆盖 Sockopt、Happy Eyeballs、FinalMask、QUIC Params、XMUX、Mux/XUDP。
7. 每个 Node 两个完整 Xray Slot A/B，同时只允许一个 Active；UI 手动切换，可短暂断流。
8. 全局 Client 身份可复用；每 Node 的用量、配额、到期、重置和启用状态独立。
9. Node、Inbound、Client 任一额度耗尽时本地立即执行限制；HY2 允许重载 Xray。
10. 中转链必须加密；默认 VLESS + RAW + REALITY。
11. Template、Node Clone、Inbound/Outbound Copy、静态订阅/链接导出。
12. Node 本地证书签发与续签；Controller 配置并首次 Push。
13. Xray 更新、系统升级、Kernel、命令执行、备份、DD/Reinstall 与状态恢复。
14. UI 可查看最终 JSON、Diff、Task 阶段和日志。

DD/Reinstall 是破坏性操作，只能由用户对明确 Node 显式触发，不得自动或定时执行；执行链必须保持
备份 → 重装后重连/bootstrap → 状态恢复。

## 流量计数清零语义

- XUI 已持久化的历史累计流量不得因 Xray 原始 counter 意外清零而丢失。同一 Xray boot 内发现原始读数
  `currentRaw < lastRaw` 时，按 counter 已意外重置处理：`delta=currentRaw`，把清零后已经产生的流量继续
  加到既有累计值。
- 用户主动重置流量周期是独立操作：只清 XUI 的本周期用量，不清历史累计，不要求重置 Xray 原始 counter，
  也不修改用于后续增量计算的 raw baseline。

## Node usage 计量模式

- 本节只定义流量用量统计口径，不是余额、账单、价格、套餐或支付等商业计费功能。
- 计量模式按每台 VPS/Node 独立配置，不是全局默认算法。
- 必须支持三种模式：`max_in_out` 取 `MAX(inbound, outbound)`；`sum_in_out` 取
  `SUM(inbound, outbound)`；`outbound_only` 只取 outbound。
- 中心 UI 必须显式配置该字段，初始默认 `sum_in_out`；生成并下发到节点的 `TrafficPolicy` 必须携带该值。
- 节点缺失或收到未知计量模式属于配置错误，直接报告失败；不得在 Agent runtime 增加隐式默认或 fallback。
- 三种模式只决定 node scope 的 usage 计算，不改变 client、inbound、outbound 原始 counter 的采集与持久化。

## Core 扩展边界

XUI 直接复用官方发布的 Xray/sing-box Core 二进制，只做外围管理。“Compiler”是把 XUI 的规范化模型
渲染为目标 Core 的配置文件，不是编译、fork 或修改 Core 源码。

P0 运行实现只做 Xray。公共 Agent 配置、健康结果、Bundle 元数据和上层编排必须使用 core-neutral 命名；
Xray 专有配置与 API 只能留在 Xray adapter 内。为未来 sing-box 保留的最小真实 seam 由以下独立能力组成：

- 配置渲染与配置测试；
- 服务 start/stop/reload/status 与 health probe；
- 需要时再由流量统计、用户变更等专用 capability 接口扩展，因为两个 Core 的 API 语义并不相同。

不得建立一个预判所有 Core 能力的巨大接口。P0 只注册 Xray adapter；`sing-box` 可作为稳定 Core 类型保留，
但 adapter 未实现时必须返回明确 unsupported，不能生成配置、启动服务或对外宣称支持。未知第三种 Core
不预留字段或框架。

Bundle 的共享边界使用 Core 类型判别和通用 Core 配置组件，不以 `XrayJSON` 作为跨模块 API；现有 Xray
compiler/runtime Function 仍是 P0 adapter 的实现，不因此改名或扩大为完整多 Core 能力。

## 中转入口身份与内部凭据

- 用户只管理和使用入口，不管理内部转发账号。用户连接入口节点（例如 JP），通过不同端口或其他明确入口
  选择该节点直接出网或经指定 RelayLink（例如 JP → SG）后由落地节点出网。
- RelayLink hop 是系统内部链路。用户入口身份只负责进入入口节点；系统为每条内部链路维护协议配置和
  relay transport credential，该凭据只负责中转节点与落地节点之间的加密转发，不属于普通 global Client，
  也不得暴露为用户可选择、创建或管理的 Client。
- C13-F06 构造 VLESS outbound 时使用对应 RelayLink 的系统内部 VLESS service credential/UUID；landing
  inbound 只接受该内部转发所需的 service identity，不复用普通 global Client 身份。
- 协议无关模型必须允许不同 relay 协议使用各自类型的内部凭据，例如 VLESS UUID 或 SS2022 PSK；不得把
  所有中转凭据写死为 UUID。但当前 P0 中转仍只授权 VLESS + RAW + REALITY，本轮不新增 Shadowsocks/
  SS2022 outbound、复杂路由、Balancer 或其他协议。
- 本合同没有决定流量统计、配额归属、共享链路复用方式或多跳链路；实现遇到这些选择时不得自行扩张。

## Agent 配置合同

`xnode-agent` 必须从 `/etc/xui/agent/config.json` 读取配置；文件缺失、不可读或无效时启动失败，不从环境
变量、CLI 或其他文件回退。JSON 根对象和 `core` 对象均拒绝未知字段，固定 schema 为：

```json
{
  "traffic_interval": "5s",
  "state_db_path": "/var/lib/xui/state.db",
  "ipc_socket_path": "/run/xui/agent.sock",
  "core": {
    "type": "xray",
    "api_address": "127.0.0.1:10085"
  }
}
```

示例端口 `10085` 不是默认值。`core.type` 与 `core.api_address` 必填；P0 只接受 `xray`，API 地址必须是
显式 loopback `host:port`。`traffic_interval` 为 Go duration string，缺省 `5s`；state DB 与 IPC socket
路径缺省分别为 `/var/lib/xui/state.db` 和 `/run/xui/agent.sock`。稳定失败 code 为
`node.agent_config_load_failed`，事件为 `NODE_AGENT_CONFIG_FAILED`，成功事件为 `NODE_AGENT_CONFIG_LOADED`；
失败上下文包含 phase/path/field（适用时）并保留底层 cause，不回显配置内容。

公共 `AgentHealth` 返回 active `core_type` 与 `core_healthy`，不得以 `xray_healthy` 固化消费者；P0 的具体
health adapter 仍检查 `xray.service`。

## 节点自下载与执行前校验

- Bootstrap 所需的 `xnode`、`xnode-agent`、Xray 等二进制由 VPS/Node 上的部署链自行下载；Controller 不为
  Bootstrap 通过 SFTP 上传这些二进制。C05-F06 仍是其他明确文件传输场景可复用的通用能力，但不是节点
  Bootstrap 二进制来源。
- 节点部署链必须先根据冻结的目标版本、架构和可信发布信息校验下载文件；文件身份、完整性或目标版本校验
  未通过时立即失败，不得安装、替换、启动或执行该文件。
- 每个下载文件只有校验通过后，才可进入对应的安装或执行阶段；不得边下载边执行，也不得把下载成功当作
  校验成功。
- P0 支持 Linux `amd64` 与 `arm64`。节点脚本必须用 `uname -m` 自动识别平台：`x86_64`/`amd64` 映射
  `amd64`，`aarch64`/`arm64` 映射 `arm64`，再自动选择该平台的精确版本 asset 与 digest；用户不手工选择
  架构。其他架构必须在下载、安装或执行前明确报不支持。
- Controller 只负责选择明确的目标版本、触发节点部署链并接收分阶段结果；下载、平台识别、asset 选择、
  校验、安装/执行的具体步骤和失败位置必须由节点侧真实报告，不得用 Controller 上传或 fake 成功替代。
- 当前 `xnode init/bootstrap` 仍要求本地已有 `-agent-binary`，不代表节点自下载链已经实现；后续 Function
  必须按 fresh Reviewer 的 ownership/provider/consumer 分析接通真实下载与校验，不得沿用旧 C07-F03
  `UploadNodeBinaries` 语义。

## 非目标

不做支付、套餐、经销商、工单、TG 通知、企业 RBAC/审计/SIEM、复杂路由、GeoIP/GeoSite、Balancer、多 Controller、节点 Web Panel、公网订阅或节点主动回连。

项目标准要求测试保持最小、最简，并且只证明当前明确功能行为；不做与功能无关的测试、覆盖率工程或形式 Gate。安全仅保留直接影响功能正确性与推进的最低边界：凭据不泄露、错误输入不破坏核心状态、危险操作目标明确且可恢复；其余安全、攻击防御、合规和审计专项一律不做，不得延迟功能交付。

旧 source 中的大型测试清单只作为按当前功能选取案例的参考，不是固定 DoD 或全量验收矩阵。功能测试
满足当前需求即可，不为复杂性、理论风险或兜底目的扩张测试。

代码实现以清晰、完整的主业务链路为第一标准：主流程与支线逻辑分离，以最少且清晰的代码实现正确业务，不提前设计低概率场景。禁止无需求引入过度防御、无限重试、多层异常捕获、理论性输入校验、低概率复杂兜底、抽象层、配置项或扩展机制。最终结果必须逻辑自洽、调用正确、数据流闭环，不能只满足表面需求。

## 不可违反的产品边界

- Web 不直接拼 Xray JSON；必须经 IR/Compiler。
- Compiler 不连接 SSH。
- Node 模块不得依赖 Controller。
- Traffic 不修改 Draft。
- Node/Inbound/Client 的额度和到期策略由独立 Traffic Policy/Binding 状态维护；部署时与 Xray 配置一起下发，但不回写 Draft。
- Template 更新不自动覆盖 Node Draft。
- 中心 Push 覆盖节点手工配置，不做反向合并。
- 配额、到期和证书续签不得依赖 Controller 在线。

## TLS `allowInsecure` 与 pinned Xray 映射

- 原始 v2.0 要求保留 `allowInsecure`，因此 XUI 的 TLS 保存模型必须继续承载该字段，不能删除、改名或在
  round-trip 中静默丢失。
- 当前唯一 pinned runtime 是 Xray-core `v26.7.28@5ca6f4b7`。该版本仍解析 `allowInsecure`，但值为
  `true` 时明确返回 removed-feature error，并要求改用显式 `pinnedPeerCertSha256` 或
  `verifyPeerCertByName`；两种替代字段不是 `allowInsecure` 的等价默认值，XUI 不得自动生成、代填或改写。
- 因此 C15-F03 对当前 pinned runtime 的映射固定为：`false` 不输出旧 wire field；`true` 返回稳定 typed
  unsupported/version-mapping error 和零输出。renderer 仍分别保留显式 pin/name、证书路径及其他已授权 TLS
  字段，不得静默忽略、伪装成功或放宽证书验证。若未来新增其他 Xray target version，再由版本 capability
  映射决定其 wire 行为。

这是既有产品保存合同到 pinned runtime 的技术版本映射，不是新的用户业务选择。

## 未决事项

- 当前没有与 runnable Controller startup 相关的未决产品事项。
- C13-F06 的 VLESS outbound relay identity 产品阻塞已由“中转入口身份与内部凭据”合同解除；是否成为下一
  ready leaf 仍须 fresh Reviewer 全局排重并验证 provider/consumer 与依赖闭环，不得直接预派。
- C07-F03 的旧 `UploadNodeBinaries` 语义已被“节点自下载与执行前校验”裁决否定；不再等待用户选择
  Controller 上传还是 Node 下载。它是否改为节点下载/校验 orchestration、拆分或由其他 Function 承担，
  必须由 fresh Reviewer 按 current ownership、调用边和实际代码收敛，不得直接保留旧上传行为。
- XUI 自有 `xnode`/`xnode-agent` 的首版架构已裁决为 Linux `amd64` 与 `arm64`，由节点脚本自动识别并选择。
  仓库当前仍没有 GitHub Release、release workflow、asset 命名或 SHA-256 manifest；这是需要实现的技术
  provider，不是产品未决事项。在真实产生可下载 asset 前不得假装节点自下载链可用。Xray 可独立使用官方
  release 的精确 tag/arch asset 与 SHA-256 digest。
- 其他领域出现会改变产品行为的选择时，由 owning PM 精确上报，不从旧 source 或既有代码反推新合同。

## SSH 节点身份自动持久化

- 首次连接节点时，系统自动接受该节点返回的 SSH host key，并按 Node 持久化。
- 已保存的 key 与节点当前 key 不同时，系统自动以新 key 替换旧值并继续连接；节点重装或地址变化不要求
  用户确认，也不提供交互式信任步骤。
- key 属于每个 Node 的动态状态，保存在 Controller 现有持久 SQLite 中并随数据库卷跨容器 rebuild 保留；
  不使用环境变量、临时 `$HOME/.ssh/known_hosts`、容器内临时文件或第二套 registry。
- 首次记录和自动替换只写一条可排错事件，包含 Node ID、endpoint 和新旧 fingerprint，不记录 credential、
  private key 或其他 secret。该事件不阻断连接。
