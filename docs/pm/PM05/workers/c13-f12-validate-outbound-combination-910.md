# C13-F12 — ValidateOutboundCombination

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现单 Function `C13-F12 ValidateOutboundCombination(outbound)`。

目标：在 `internal/xraymodel/outbound/**` 建立 PM05-owned 最小 typed outbound aggregate，并实现只读、
确定性的 P0 protocol/transport/security/FinalMask 组合校验，返回现有 `ir.ValidationReport`。只引用而不复制
PM06-owned `transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`。

输入/输出与接口：新增 outbound package 的 `Config`（或保持本包风格的同等最小名称），字段必须直接使用
`ir.ProtocolKind`、`transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`；公开函数签名为
`ValidateOutboundCombination(outbound Config) ir.ValidationReport`。不修改 `ir.ValidationReport` 或 PM06 类型。

冻结 P0 组合：

- VLESS：只接受 RAW/XHTTP/WebSocket/gRPC；security 只接受 None/TLS/REALITY；WebSocket + REALITY 非法；
  FinalMask 在组合层允许。
- Hysteria2：只接受 Hysteria transport + TLS；FinalMask 在组合层允许。
- Freedom、WireGuard/WARP、SOCKS5、HTTP、Blackhole：当前 builder 合同不携带 stream/security/FinalMask；
  transport 使用零值 `transport.Config{}` 表示不适用，security 使用 `security.KindNone`，FinalMask 必须为空。
  非零 transport kind、非 None security 或非空 FinalMask 分别报对应 UI path。
- unsupported protocol 只报 protocol finding，不推断其他组合错误。FinalMask 是否为空只看 TCP/UDP 是否有
  元素或 `QuicParams != nil`；空但 non-nil slice 仍视为空。

失败语义：finding 使用 `ir.SeverityError`、稳定 namespaced machine code 和精确 UI path：`protocol`、
`transport.kind`、`security.kind`、`final_mask`。固定次序或显式稳定排序；不得修改、纠正、替换输入。
本 Function 不检查 transport/security settings arm 与 FinalMask nested field 值，不调用也不复制 PM06-owned
validator 规则；catalog 明确 C13-F12 无 direct callee。

调用关系：direct callers 是 C13-F05/F06/F07/F08/F09/F10/F11；本任务只提供 validator，不实现 caller，也不
伪造调用链。完成后向 PM 精确交接各 caller 如何构造 aggregate。

允许产品路径：仅 `internal/xraymodel/outbound/**`。允许 Worker 文档路径：仅本文件及同目录直接相关 task
证据。`internal/xraymodel/transport/**`、`security/**`、`advanced/**`、`ir/**`、PM README、archive/index、
catalog、`go.mod` 和其他 Function 均只读；若必须修改，停止并向 PM 报告精确路径、影响和选择。

最小验证：表驱动覆盖所有合法 P0 protocol 组合与代表性非法 transport/security/REALITY-WebSocket/
FinalMask；稳定 UI path、确定性、输入不变、空 slice 语义。必须运行：

- `go test -count=1 ./internal/xraymodel/outbound/...`
- `go test -count=1 ./internal/xraymodel/...`
- `go vet ./internal/xraymodel/...`
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`
- `git diff --check`

Reference：固定 Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。只围绕当前字段查看
`infra/conf/xray.go`、`infra/conf/transport_internet.go`、`infra/conf/hysteria.go`；在本文件记录实际文件、采用
与拒绝内容。不得把 Xray 的通用 outbound stream 能力扩张为 current P0 builder 合同。

GitHub：PM tracking #22；唯一 Function Issue #910；唯一 branch
`pm05/c13-f12-validate-outbound-combination`；唯一产品 PR #911 由 PM 创建并管理。

不在本任务处理：C13-F05–F11、C11-F04、C16-F06、C15-F03、C17-F01/F02/F03、C23-F09、N05-F01；不
裁决 allowInsecure/removed-feature 冲突，不新增 registry/通用 schema/共享 error kernel，不删除任何业务
fallback、备用流程、降级或历史兼容逻辑，不扩张安全、审计、合规、覆盖率或防御性工程。

文档整理：本文件保存 Worker preflight、实现、Reference、验证与 Ready handoff 证据；Ready 前去重并修正
过时 current。只有本任务相关内容确需迁移历史时，写明建议位置与索引项交 PM，由 PM 同 lifecycle 完成。

上下文规则：严格从 `docs/README.md` 唯一启动链进入 Worker route，再读取本文件、C13-F12 active catalog/
call edges/Reference manifest、直接相关现有代码与测试；需要旧证据时只查 Git/GitHub 与相关 Worker task，
不得通读历史。使用创建流程实际分配的独立 cwd/worktree、
当前 `capi` 用户自己的 HOME/CODEX_HOME/配置/认证/token 与完全访问，不进入共享 `/work/xui`、PM/Supervisor/
旧 Worker 或其他 Role worktree。fresh 核验 Session/Role、模型 `gpt-5.6-luna` / reasoning `max`、用户/权限、
cwd/worktree、Git/GitHub、branch/baseline；发现 current/代码/GitHub 冲突或关键产品歧义，立即向唯一 PM 上报，
不得补造行为。禁止列举、读取、恢复或管理任何 Zcode 对象。

## Worker preflight / handoff

- 2026-08-30 fresh Worker preflight（PM 已验收 Active）：正式 Worker Session ID 为
  `01a051f3-0f9c-7f82-aa38-0f26ba09d41b`，Role 为唯一 `C13-F12` Worker；模型
  `gpt-5.6-luna`，reasoning `max`。PM 新授权 head 为
  `bbd42a2cf4a2e5bcd612ebcd497562ecc8dce0a4`，已在本 worktree 以
  `git pull --ff-only origin pm05/c13-f12-validate-outbound-combination` clean fast-forward
  到达。
- 运行环境：Linux 用户 `capi`（uid 1002；gid 0；组 `root,uucp,sudo`），使用自己的
  `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、配置、认证与 token；具备 root 级权限能力，
  未切换 Linux root 用户。当前 sandbox 为完全访问（danger-full-access），approval policy 为
  `never`。创建流程实际分配的 cwd/worktree 为
  `/home/capi/.codex/worktrees/a097/xui`，本 Worker 只在此路径工作。
- fresh Git/GitHub：当前 branch 唯一为 `pm05/c13-f12-validate-outbound-combination`；授权起点
  `1e8eb510f68ebf5eba94c46da18cc679e2aa3f34` 与 baseline
  `f0f731fe41f7bbd5d453d4964d9979dee29d05dd` 均为 HEAD 祖先；origin/main、tracking branch、
  HEAD 与 PM 授权 head 将在实现前再次核验。GitHub 使用当前 `capi` 用户自己的认证，tracking
  Issue/PR 为 #22/#910/#911，唯一产品 PR 为 #911。
- 禁止范围已确认：不枚举、读取、恢复或管理任何 Zcode 对象；不进入其他 worktree；只修改
  `internal/xraymodel/outbound/**` 与本任务文件。

## Implementation

- 2026-08-30：新增 `internal/xraymodel/outbound/outbound.go` 与
  `internal/xraymodel/outbound/outbound_test.go`。`outbound.Config` 直接引用
  `ir.ProtocolKind`、`transport.Config`、`security.SecurityConfig`、`advanced.FinalMaskConfig`；
  `ValidateOutboundCombination` 只读取这些值并返回现有 `ir.ValidationReport`。
- 冻结矩阵已实现：VLESS 接受 RAW/XHTTP/WebSocket/gRPC 与 None/TLS/REALITY，单独拒绝
  WebSocket+REALITY；Hysteria2 只接受 Hysteria+TLS；Freedom/WireGuard/SOCKS5/HTTP/Blackhole
  只接受零值 transport、`security.KindNone` 和空 FinalMask。VLESS/Hysteria2 的 FinalMask 只做
  组合层放行，不读取 nested mask/QUIC 值；standalone 的 FinalMask 仅以 TCP/UDP 长度和
  `QuicParams != nil` 判定，non-nil empty slice 仍为空。
- 稳定 codes 与 UI paths：`outbound.protocol_unsupported` → `protocol`；
  `outbound.transport_unsupported` → `transport.kind`；`outbound.security_unsupported` →
  `security.kind`；`outbound.transport_security_incompatible` → `transport.kind`；
  `outbound.final_mask_unsupported` → `final_mask`。unsupported protocol 只返回 protocol finding。
  其他 finding 按 protocol → transport → security → incompatibility → FinalMask 的固定追加顺序
  生成；不排序、不修改或替换输入。
- 测试覆盖全部合法 P0 transport/security 组合、Hysteria2、五类 standalone protocol、
  WebSocket+REALITY、错误 transport/security/FinalMask、unsupported protocol 仅 protocol、
  确定性、输入不变、non-nil empty slice 和 nested settings 不校验。

## Reference evidence

- 固定 Reference 已在本 Worker worktree 的 ignored `reference_projects/Xray-core` checkout，
  HEAD 为 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`（Xray-core `v26.7.28`）。实际查看文件仅为：
  `infra/conf/xray.go`、`infra/conf/transport_internet.go`、`infra/conf/hysteria.go`。
- 采用：`xray.go` 的 `OutboundDetourConfig.StreamSetting` 证明 outbound 可携带 stream surface；
  `transport_internet.go` 的 pinned `TransportProtocol.Build` 与 `StreamConfig.Build` 证明当前
  RAW/XHTTP/WebSocket/gRPC/Hysteria transport 名称，以及 REALITY 允许 RAW/XHTTP/gRPC、拒绝
  WebSocket 的组合事实；`hysteria.go` 的 `HysteriaClientConfig` 证明 Hysteria client 的 version 2
  基础语义。当前 validator 只使用这些组合层事实。
- 拒绝/不采用：Xray 的完整 outbound schema、settings arms、字段值校验、KCP/mKCP、HTTP/QUIC/
  HTTPUpgrade、其他 outbound protocol、deprecated/removed feature 语义，以及任何 Xray 或
  PM06 nested validator 规则；不把通用 `streamSettings` 能力扩张为当前 P0 builder 合同。

## Verification

- `go test -count=1 ./internal/xraymodel/outbound/...`：PASS（`ok github.com/wcyws/xui/internal/xraymodel/outbound`）。
- `go test -count=1 ./internal/xraymodel/...`：PASS（advanced/compiler/inbound/ir/outbound/security/transport 全部通过）。
- `go vet ./internal/xraymodel/...`：PASS（无输出，exit 0）。
- `test -z "$(gofmt -l internal/xraymodel/outbound)"`：PASS（exit 0）。
- `git diff --check`：PASS（exit 0）。提交前另行执行 staged diff check 与显式路径检查。

## Ready handoff

- Function：`C13-F12 ValidateOutboundCombination(outbound)`；实现 commit
  `bae2538`（`feat(pm05): validate outbound combinations`）已 push 到唯一 branch
  `pm05/c13-f12-validate-outbound-combination` 与 PR #911；tracking 为 #22，Function Issue 为 #910。
- 实际修改路径仅为 `internal/xraymodel/outbound/outbound.go`、
  `internal/xraymodel/outbound/outbound_test.go` 与本任务文件；未修改 transport/security/advanced/ir、
  PM README、catalog、archive/index、go.mod 或其他 Function。
- 稳定矩阵/路径：VLESS 的 transport 为 RAW/XHTTP/WS/gRPC，security 为 None/TLS/REALITY，
  WS+REALITY 报 `outbound.transport_security_incompatible` at `transport.kind`；Hysteria2 为
  Hysteria+TLS；Freedom/WireGuard/SOCKS5/HTTP/Blackhole 为 zero `transport.Config{}` +
  `security.KindNone` + empty FinalMask。VLESS/Hysteria2 允许 FinalMask；standalone 的非空 FinalMask
  报 `outbound.final_mask_unsupported` at `final_mask`。所有 finding 均为 `SeverityError`，顺序固定，
  输入保持不变；unsupported protocol 只报 `protocol`。
- 下游精确构造：C13-F05 使用
  `Config{Protocol: ir.ProtocolFreedom, Transport: transport.Config{}, Security: security.SecurityConfig{Kind: security.KindNone}, FinalMask: advanced.FinalMaskConfig{}}`；
  C13-F06 使用 `ProtocolVLESS`、`Transport.Config{Kind: KindRaw|KindXHTTP|KindWS|KindGRPC}`、
  `SecurityConfig{Kind: KindNone|KindTLS|KindReality}` 和可选 FinalMask（WS 不得配 REALITY）；
  C13-F07 使用 `ProtocolHysteria2`、`Transport.Config{Kind: transport.KindHysteria}`、
  `SecurityConfig{Kind: security.KindTLS}` 和可选 FinalMask；C13-F08/F09/F10/F11 分别使用
  `ProtocolWireGuard`/`ProtocolSocks`/`ProtocolHTTP`/`ProtocolBlackhole`，其余三项分别为
  zero transport、`KindNone`、空 FinalMask。各 caller 仍负责自己的 nested settings/build fields，
  本 validator 不检查或替换这些值。
- Reference 采用/拒绝、allowlist 与完整验证命令已在上文记录；技术债为 none，blocker 为 none。

## PM fixed-head acceptance

- PM 在 exact repaired Ready head `dabf8e579c646cdd60f04c000984c7373b473cb5` 核对完整 diff 与 allowlist：
  产品仅新增 `internal/xraymodel/outbound/outbound.go`、`outbound_test.go`；Worker 文档仅本任务文件；其余
  变更是 PM05 README 与 PM-owned archive/index lifecycle。未修改 PM06-owned transport/security/advanced、
  shared IR、`go.mod` 或其他 Function。
- `outbound.Config` 直接引用四个既有 typed seam；validator 无 direct callee，只检查 frozen combination，
  不复制 nested schema/validator。VLESS/Hysteria2 与五类 standalone 协议的数据流、稳定 codes/paths、固定
  finding 顺序、unsupported protocol 单 finding、non-nil empty slice、确定性与输入不变均有直接测试。
- PM 现场通过 `go test -count=1 ./internal/xraymodel/outbound/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 baseline diff check。
  docs-only repair 仅修正 Worker Session ID 与 FinalMask wording，`git diff --check` 通过。
- Reference 记录与 pinned source 一致；未删除 fallback、备用流程、降级或历史兼容逻辑。技术债 none，
  blocker none；允许合并原 PR #911。

## Lifecycle closeout

- 唯一产品 PR #911 已以 merge commit `b55f98c78c444ceaa5bb6bdd4cf3936efc2443f3` 合入 `main`；Function
  Issue #910 已关闭。final PR head `286c26d7d4e2207193d421a18916f4651ac7078d`；实现 commit
  `bae253801b87a5004f417d0386a2b192274b9d15`；repaired Ready head
  `dabf8e579c646cdd60f04c000984c7373b473cb5`。
- merged-main 上 outbound/full xraymodel tests、xraymodel vet、gofmt 与 baseline diff check 全部通过。
- Worker 最终确认 detached worktree clean 且无未推送 Worker commit；Session
  `01a051f3-0f9c-7f82-aa38-0f26ba09d41b` 已归档，assigned worktree、本地 branch 与远端产品 branch 已
  clean 回收。
- C13-F12 完成只解除 C13-F05–F11 的 validator 前置；未实现或启动这些 caller、C11-F04 或其他 Function。
