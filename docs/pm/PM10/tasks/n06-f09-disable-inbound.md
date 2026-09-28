# N06-F09 DisableInbound — #1572

## 冻结目标与依赖

唯一 Function 为 N06-F09，PM 为 `PM10-1572`，直接上级 `SUPERVISOR`；[Function #1572](https://github.com/wcyws/xui/issues/1572)、[tracking #715](https://github.com/wcyws/xui/issues/715)、[主线 #1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm10-n06-f09-inbound-1572`，原冻结起点 `0202b141a5829ef0a2ca0ac2cf1cfe2bad03a370`；已 fetch/read 并集成 origin/main `45c1b6a534ffc7161da2e479437e74ba85bba898`，当前合并提交 `1869c256b66de9e95fb5451fe965ecd54c6d3dee`。本文件是 Worker route；provider/tool 版本已取得，Supervisor 已解除 Worker 冻结，Worker 将从本次文档更新后的固定提交创建。

本片让 quota 对 caller 指定的一个受管理业务入站执行真实运行时禁用，保留其他业务入站及 Core API/Agent/SSH 管理能力。只处理 P0 `vless`/`hysteria` 入站；不删除完整配置中的入站、不停止 Core、不写 policy/账本/执行报告。后继 N06-F05 在 Core 每次重建后重新施加完整当前计划（包括其他协议），全部真实动作成功才业务 ready。本片成功只表示本次运行中 handler 被移除，不表示旧连接已断、重启后仍被禁用或完整 Apply 已成功。

**provider 已交付：**PM08 [#1575/#1580](https://github.com/wcyws/xui/pull/1580) merge `505ec4e0dce83580aafa000f36b519e192ebc6a3` 提供 `(*xray.UserProvider).RemoveInbound(ctx context.Context, actualTag string) error`。实现使用 caller 显式 endpoint/context，以一次阻塞 gRPC dial 加一次官方 `HandlerService.RemoveInbound` RPC 发送 `RemoveInboundRequest{tag: actualTag}`；dial、RPC、context 与未知 tag 的真实 Core cause 均保留，无配置写入、Core 重启、策略/账本/runtime state、重试或 fallback。`command.proto` 及两个 generated Go 文件已再生并逐字节核对；固定官方 Xray 目标移除、控制入站/API 保持、未知 tag/context cause 与既有 Add/RemoveUser 回归均有真实 PASS 证据。PM10 不实施该 provider，仅消费此窄 seam。

## 消费者输入输出与直接调用

```go
type InboundRemover interface {
    RemoveInbound(context.Context, string) error
}

type InboundDisableRequest struct {
    Plan           EnforcementPlan
    InboundID      string
    CompleteConfig []byte
}

func DisableInbound(ctx context.Context, provider InboundRemover, request InboundDisableRequest) error
```

Caller N06-F05 拥有同次完整 `EnforcementPlan`、真实完整 Xray JSON、其对应的当前运行 Core API endpoint 与独占应用窗口；它按判定明确选稳定 `InboundID`，构造已绑定该 endpoint 的 PM08 provider。本函数在 Plan 中按稳定 ID 找唯一 `InboundPlan`，取得实际 `XrayTag`/`Protocol`，并在同次完整 JSON 的 `inbounds` 中核 tag 唯一且协议一致；只接受 `vless` 或 `hysteria`，不能作用 API 入站。F01 Plan 与七字段 maps 是最终 tag/成员身份映射，不提供用户认证材料；整入站移除不需要也不推导 UUID、Flow 或 Hysteria auth。目标不明、映射冲突或配置不符时返回错误且不调用 provider；匹配后只调用一次 `provider.RemoveInbound(ctx, actualTag)`。真实 provider/Core 错误带稳定 ID/tag 上下文并以 `%w` 保留 cause；不吞未知 handler，不重试、回滚、restart 或 fallback。返回 nil 只代表该 RPC 对本次运行 Core 成功，仍由 F05 判断其余限制与业务 ready。

这个签名是 PM10 消费者冻结 seam，实际 provider 已按上述接口交付。Worker 只实现同次 Plan/完整 JSON 的稳定 `InboundID`→唯一实际 tag/protocol 校验及一次窄接口调用；PM 在固定实现路径后把 N06-F09 获准的 catalog 语义字段和真实直接调用边同步，不增加 Function ID/点数，不捏造 N04-F09 或新编号 active edge。PM10 不实施 N06-F05/F10、完整 Apply/Push/Agent、F12 资格同步、PM08 provider 或新 schema/第二配置来源；不删除业务代码或四字段 collection 链。无获准未完成债。

## Worker 精确 allowlist 与启动条件

唯一正式 Worker 将由 PM10 在项目 `.worktrees/` 分配干净 detached 树，模型 `gpt-6-sol/high`、完全访问/never，消息箱 `WORKER-PM10-1572`，直接上级 `PM10-1572`；Supervisor 已解冻，创建前固定提交须包含本次合同/版本更新，随后补本段实际 thread/turn/cwd/HEAD/ID。Worker 仅可新增或修改：

1. `internal/node/quota/disable_inbound.go`
2. `internal/node/quota/disable_inbound_test.go`
3. `internal/node/quota/disable_inbound_integration_test.go`
4. 本文件（仅实施、测试和版本取得证据）

PM 独占 `docs/pm/PM10/README.md`、本片授权的 N06-F09 catalog 行/合同/直接调用双方和 edge、#1572/#715/下游、唯一 PR 与验收合并。Worker 不改 PM08/xray、其他 F06/F07/F08/F05/F10 文件、generated proto、go.mod、全局文档或范围外文件；确有缺口向 PM 报精确位置。Worker 不读/管理 Zcode，冲突经 Worker→PM10→Supervisor 原链。

## 最小真实证明

生产 quota 消费者 → PM08 真 provider → 固定官方 Xray 临时 Core：从真实完整 Xray 配置/Plan 指定一个业务入站，调用前目标与控制业务入站均可认证并往返；调用后目标新连接/认证失败，另一业务入站仍可用，Core API 仍能响应。真实未知 tag/Core RPC 或 context 错误须保 cause，不能以测试替身、单纯语法检查或自行构造成功值代替。定向核同次配置的稳定 ID/tag/协议匹配和错误时 provider 零调用即可；不扩 provider 错误矩阵、安全专项或全仓回归。PM 在唯一 PR 固定 head 独立运行上述真实消费测试，并核完整修改链与未完成边界。

## Reference 实读与取舍

- 官方 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`app/proxyman/command/{command.proto,command.go}` 的 `RemoveInboundRequest{Tag}`/`handlerServer.RemoveInbound` 直达 `inbound.Manager.RemoveHandler`；`app/proxyman/inbound/inbound.go` 按 tag 关闭并删除 handler，缺 tag 返回错误；`main/commands/all/api/inbounds_remove.go` 是 CLI 调用过程。采用一次按真实 tag 的 RPC 及其真实错误，不采用 CLI 的默认 endpoint、从文件猜目标或流程替身。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/xray/api.go` 的 `DelInbound` 用同一 `RemoveInbound` RPC；`internal/web/service/{inbound_disable.go,inbound_traffic_apply.go}` 把额度/到期失效转成本地移除。XUI 只采用运行时按 tag 移除机制，不复制其本地额度/数据库启用字段、缺 handler 当成功或失败后重启 fallback；XUI 的 A/B 产品语义与 F05 重施加仍以 PRODUCT 为准。
- XUI 已读 `internal/node/xray/{add_vless_user.go,remove_vless_user.go,replace_hysteria_users.go,handler/command/command.proto}`、`internal/node/quota/{evaluate_all_policies.go,apply_hysteria_client_changes.go}`、`internal/xraymodel/compiler/inbounds.go`。`InboundPlan` 持稳定 ID/最终 tag/协议，实际 JSON 为 `vless`/`hysteria`；不借 N04-F09 的 Hysteria 专用合同删除整个入站。

## 版本、通信与交付

Worker 从 `docs/README.md` 唯一链读完整 `USER_REQUIREMENTS`/`DELIVERY`，按本 route 读取 PRODUCT 高级身份/中心应用/两层限制、ARCHITECTURE 总体框架/依赖方向与配置单一来源、N06-F09/F05/F01 和真实 PM08 provider 合同/调用边，再实际读上述 Reference 源码及已交实现；按动作读 `GITHUB`、`CODEX_ROLE_WORKFLOW` 的通信/创建/归档。唯一通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`。首次核真实 thread/非空 turn/cwd/HEAD/模型/权限/文档版本并 report status；新文档实际 fetch/read/集成后回执 commit/blob。Worker 提交 allowlist 实现/必要证据，用 delivered 返回固定 commit、实际测试及剩余边界，然后自然 final；PM 独立验收、合并、Issue/下游及 Worker 收口。

## 实施与验收证据

PM08 provider 已交付并由 PM10 实取；唯一 Worker `WORKER-PM10-1572` 从 `aee452dc09ee1d54142947d828e58a9a83f4711d` 创建，thread `01a0e735-b35b-7632-83ff-56667b1d89ef`、首 turn `01a0e735-b446-7201-ae86-8bd4ca9efb57`，产品提交 `55f3ba96355a7be18c220b3c9506cee47e7742c8` 已由 PM 原样集成为固定产品 head `b9143809`；delivery `262/263` 已实际验收并 accepted，Worker turn 自然 completed/error=null。allowlist、固定 Reference/provider/pinned binary 及测试证据见下方；本片产品实现已完成，仍待 PM catalog/PR/Issue/#715 下游收口。provider 交付证据：[PM08 验收](https://github.com/wcyws/xui/pull/1580#issuecomment-5865460637)、[最终包](https://github.com/wcyws/xui/issues/1575#issuecomment-5865465083)。

## Worker 实施证据

- 实际 Worker detached HEAD 基于冻结提交 `aee452dc09ee1d54142947d828e58a9a83f4711d`；实现范围仅新增 `internal/node/quota/disable_inbound.go`、`disable_inbound_test.go`、`disable_inbound_integration_test.go` 与本任务文件。
- `DisableInbound` 保留冻结签名和 `InboundRemover` seam：从同次 `EnforcementPlan` 按稳定 `InboundID` 唯一解析实际 `XrayTag`/`Protocol`，在同次完整 JSON 的 `inbounds` 中核 tag 唯一、协议一致，仅接受 `vless`/`hysteria`；API/缺失/重复/冲突/非法输入在 provider 前返回错误。成功路径对实际 tag 只调用一次 `RemoveInbound`，provider cause 以 `%w` 保留并带稳定 ID/tag/protocol 上下文。
- Reference/依赖版本实际取得：官方 Xray Reference `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；PM08 provider 已集成提交 `505ec4e0dce83580aafa000f36b519e192ebc6a3`；pinned binary `/work/xui/.local/pm08-n04-f07-1524/xray` 版本 `26.7.28 / 5ca6f4b`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。
- `export PATH=/usr/local/go/bin:$PATH; gofmt -w internal/node/quota/disable_inbound.go internal/node/quota/disable_inbound_test.go internal/node/quota/disable_inbound_integration_test.go`：PASS；`git diff --check`：PASS。
- `export PATH=/usr/local/go/bin:$PATH; go test ./internal/node/quota -run '^TestDisableInbound' -count=1 -v`：4 个定向单测组 PASS；未设置 `XRAY_BINARY` 时 pinned 集成测试按合同 SKIP。
- `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/quota -run '^TestDisableInboundAgainstPinnedXray$' -count=1 -timeout=180s -v`：PASS；真实 quota consumer→`xray.NewUserProvider(endpoint).RemoveInbound`→pinned Core，调用前目标/控制业务入站均认证往返且 API 响应，调用后目标新连接失败、控制业务入站与 API 仍可用。

本片仍不实现 N06-F05/F10、完整 Apply/Push/Agent/资格同步或业务 ready；PM10 需在固定 commit 上独立验收并负责产品分支、PR、Issue/#715、下游交接及 Worker 收口。
