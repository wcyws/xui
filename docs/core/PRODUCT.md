# XUI 产品基线

本文件是 current 规范化产品合同，所有 Role 以此判断产品行为。`docs/source/planning_v2.0/` 只保留原始
规划与细节证据；与本文件冲突时，不得用旧 source 覆盖 current 裁决。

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

## P0 功能

1. 完整 Xray Draft：Inbound、Outbound、Client、Transport、Security、Advanced Stream、Certificate、Slot；Traffic Policy/Binding 是独立状态，不属于 Draft。
2. Protocol / Transport / Security 分层；VLESS Encryption 属于协议配置。
3. P0 Inbound 仅包含 VLESS、Hysteria2；严格按原始 v2.0 快速上线，不在当前阶段扩张其他复杂协议。
4. Outbound：Freedom、VLESS、Hysteria2、WireGuard/WARP、SOCKS5、HTTP、Blackhole。
5. Transport：RAW、XHTTP、WebSocket、gRPC、Hysteria Transport。
6. Security：None、TLS、REALITY；覆盖 Sockopt、Happy Eyeballs、FinalMask、QUIC Params、XMUX、Mux/XUDP。
7. 每个 Node 两个完整 Xray Slot A/B，同时只允许一个 Active；UI 手动切换，可短暂断流。
8. 全局 Client 身份可复用；每 Node 的用量、配额、到期、重置和启用状态独立。
9. Node、Inbound、Client 任一额度耗尽时本地立即执行限制；HY2 允许重载 Xray。
10. 中转链必须加密；默认 VLESS + RAW + REALITY。
11. Template、Node Clone、Inbound/Outbound Copy、静态订阅/链接导出。
12. Node 本地证书签发与续签；Controller 配置并首次 Push。
13. Xray 更新、系统升级、Kernel、命令执行、备份、DD/Reinstall 与状态恢复。
14. UI 可查看最终 JSON、Diff、Task 阶段和日志。

## Core 扩展边界

P0 运行实现只做 Xray，但必须保留未来接入 sing-box 的最小 Core Adapter 接口。只保留当前架构真正需要
的 seam/边界，不实现 sing-box，不为未知第三种 Core 提前增加抽象、字段或扩展框架。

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

## 未决事项

- 当前没有与 runnable Controller startup 相关的未决产品事项；其他领域出现会改变产品行为的选择时，
  由 owning PM 精确上报，不从旧 source 或既有代码反推新合同。
