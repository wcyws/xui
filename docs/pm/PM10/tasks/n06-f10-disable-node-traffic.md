# N06-F10 DisableNodeTraffic — #1587

## 目标与真实依赖

唯一 Function N06-F10，owner `PM10-1587`，直接上级 `SUPERVISOR`；[任务 #1587](https://github.com/wcyws/xui/issues/1587)、[tracking #715](https://github.com/wcyws/xui/issues/715)、[主线 #1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm10-n06-f10-node-1587`，冻结起点 `31d02b76fe70239e0028f1e2ea073d50002b305c`；先行 F09 终态纯文档提交 `729eae818530820d09414e189a913968f80df9ef` 已推送并由 Supervisor 实际取得。本文件是唯一 Worker route，实际工作树、固定启动 HEAD、thread/turn 与交付证据见下文。

本片在节点 A 已耗尽时，从 caller 同次完整 `EnforcementPlan` 和真实完整 Xray JSON 找齐本节点所有 P0 `vless`/`hysteria` 业务入站，逐个复用已交 [N06-F09](n06-f09-disable-inbound.md) 的 `DisableInbound` → PM08 [真实 `UserProvider.RemoveInbound`](https://github.com/wcyws/xui/pull/1580) → 当前运行 Core。所有目标成功后，该 Core 中全部业务入站不能再接受新连接；Core API、Agent 和 SSH 管理保持。只移除运行中 handler，不修改完整配置、策略、账本、Node SQLite 执行报告或 Core 进程；不保证已有连接立即断开、重建后仍受限或业务 ready。N06-F05 后续持完整计划负责全部限制协调、Core 重建后重施加和 ready，完整 Apply/Push/Agent/中心 B 资格同步仍属后继。

真实输入来源：N06-F01 `EvaluateAllPolicies` 从完整七字段策略和准确 node `CycleUsage` 返回原序 `EnforcementPlan{NodeID,Node,Inbounds}`；A 满额时 `Node=Decision{Allowed:false,Reason:"node_quota"}`。每个 `InboundPlan` 保留稳定 `InboundID`、最终 `XrayTag`、`Protocol`，包含空成员入站；它是目标映射，不是 UUID、Flow、Hysteria auth 或任何认证材料。caller N06-F05 拥有同次真实完整 Xray JSON、与当前运行 Core 匹配的显式 API endpoint 及独占执行窗口，并构造绑定该 endpoint 的 PM08 provider。本片不读取 DB、不重评额度、不从最终 JSON 反造计划或新配置来源。

## 冻结 API、目标与结果

```go
type NodeTrafficDisableRequest struct {
    Plan           EnforcementPlan
    CompleteConfig []byte
}

func DisableNodeTraffic(ctx context.Context, provider InboundRemover, request NodeTrafficDisableRequest) ([]string, error)
```

返回的 `[]string` 是本次 RPC 已成功移除的**稳定 InboundID**，按 `Plan.Inbounds` 原序；不是 tag、成员、认证身份或持久已执行记录。只有所有目标的真实 `RemoveInbound` 均成功时 `err == nil`。caller 不能仅凭这个结果宣称完整 Apply 或 Core 重建后的限制已就绪。

1. 在首个 RPC 前核 `ctx`、provider、`Plan.Node` 必须是 A 耗尽的 `Allowed=false, Reason="node_quota"`；拒绝零值/允许决定。完整 JSON 中所有 `protocol="vless"/"hysteria"` 业务入站须与 `Plan.Inbounds` 一一对应，稳定 ID、实际 tag、协议由已交 F09 按同次配置逐项验证；没有 Plan 外业务入站，也没有只在 Plan 中的目标。非业务入站（含 Core API）不进入目标。空业务目标、重复/缺失/冲突或坏配置均报错，返回 nil 列表且零 provider 调用。空成员业务入站在 A 耗尽时仍是目标；F03 的 `no_members` 不单独命令删除入站。
2. 预核成功后依 `Plan.Inbounds` 原序，对每个稳定 `InboundID` 调用一次 `DisableInbound(ctx, provider, InboundDisableRequest{Plan, InboundID, CompleteConfig})`，始终传同一份 Plan 和 JSON；F09 对该目标只调用一次 PM08 provider。真实 Core 已缺 handler 仍是错误，不改成成功。
3. 首次实际移除失败即停：返回此前成功的稳定 ID 列表与带失败 ID/tag 上下文、以 `%w` 保留 F09/provider/Core/context cause 的 error；失败项不计成功，后续项不执行，已成功项不回滚。不重试、不重启、不 fallback、不缓存或写第二 truth。预核错误无部分动作，执行中错误如实暴露部分结果。

本片直接调用 N06-F09，真实 provider 由 F09 间接调用；不新增 PM08 Function ID。F05→F10、F05→F09 保持既有调用边，PM 已据固定产品路径同步 F10→F09、F09 的直接 caller 与 F10 精确 catalog 语义字段，其他 ID/owner/points 不动。本片无缺失的跨 PM provider，未越权实现。

## Worker 精确 allowlist 与最小证明

PM 已分配项目 `.worktrees/` 的干净 detached Worker 树，冻结提交含本合同和 README。唯一 `WORKER-PM10-1587` 获准新增/修改：

1. `internal/node/quota/disable_node_traffic.go`
2. `internal/node/quota/disable_node_traffic_test.go`
3. `internal/node/quota/disable_node_traffic_integration_test.go`
4. 本任务文件（仅启动/实施/测试/取版证据）

PM 独占 `docs/pm/PM10/README.md`、获准的 F10/F09 catalog 与直接调用边、Issue/#715/#1403、唯一 PR、固定 head 验收/合并和 Worker 生命周期。Worker 不改 F09/F01/F05/F06/F07/F08、PM08/xray、shared contract、迁移、go.mod、Agent 或全局文档；必要直接调整先报 PM 精确位置。无获准未完成债，不删业务代码或 fallback。

最小证明：定向预核/部分失败测试证明 A 决定、空目标、同次完整配置覆盖与稳定 ID 原样、混合 VLESS/Hysteria 目标、API 排除、零调用输入错、按序首错/先前成功/后项不动及 wrapped cause。另以固定官方 Xray `26.7.28 / 5ca6f4b` 的真实完整配置启动至少两个业务入站和 API：调用前业务认证往返/API 响应，F10→F09→生产 PM08 provider 后两个目标新连接均失败，API 仍响应；以真实 Core 缺 handler 或 context cause 证明失败项及必要部分结果，不用 mock/noop 冒充该链。只跑本包 `^TestDisableNodeTraffic` 定向测试、`gofmt -l` 与 `git diff --check`；PM 已在唯一 PR 固定产品 head 独立复核真实链和必要定向证明，不重做前片矩阵或全仓专项。Agent/SSH 保持来自无操作管理通道的调用边界，不冒称已做端到端 SSH 测试。

## Reference 实读与取舍

- 官方 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`app/proxyman/command/command.go:81-83` 一次 `RemoveInboundRequest{Tag}` 到 `inbound.Manager.RemoveHandler`；`app/proxyman/inbound/inbound.go:72-91` 只关闭/删除该 tag 的 handler，缺 tag 报错；`main/commands/all/api/inbounds_remove.go` 对多个 tag 按序调用并在首错停止。采用按实际 tag 顺序执行和真实错误；不采用 CLI 默认 endpoint、从文件猜目标或停整个 Core。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/web/service/inbound_disable.go`、`inbound_traffic_apply.go` 将失效入站转运行时 `DelInbound`；`internal/xray/api.go:160-172` 发同一 RPC。`internal/web/service/inbound.go:1463-1493` 的批量删除继续处理失败并汇总 skipped；XUI 只采用运行时按 tag 移除机制，不复制其 DB `enable` 变更、独立入站额度、吞缺 handler、失败后重启或继续处理失败目标。F10 沿 XUI 已交 F06/F07 与官方 CLI 的首错边界报告部分结果，Node A 与中心 B 含义仍以 PRODUCT 为准。

## 启动、通信与收口

Worker 已从 assigned cwd 按 `docs/README.md` 唯一启动链读取 USER_REQUIREMENTS/DELIVERY，并以本文件为 route；定向读取 PRODUCT 的 P0/高级身份/中心应用/两层限制、ARCHITECTURE 的总体框架/Node边界/单配置/依赖方向、catalog N06-F10/F09/F05/F01、真实代码/provider 与 Reference。按动作读取 GITHUB、CODEX_ROLE_WORKFLOW 的连接/创建/通信/收口；F09 任务仅作本片依赖和文档修正证据。消息箱 `WORKER-PM10-1587`，直接上级 `PM10-1587`；使用统一 `/work/xui/tools/role-mailbox/role-mailbox` 与共享库 `/work/xui/.local/role-mailbox/state.sqlite3`。实核 `gpt-6-sol/high`、完全访问/never、自有 HOME/CODEX_HOME/auth、真实 thread/非空 turn/cwd/HEAD；新 README 已实际 fetch/read/集成并按原 ID 回执。Worker 仅提交允许路径，以 delivery #268 报固定 commit/真实测试/Reference/剩余边界并自然 `completed/error=null`；PM 已完成固定 head 验收与 delivery 接受。Worker 未管理 Zcode；归档与资源终态以 #1587 交付包为准。

## 实际启动与交付证据

唯一 Worker `WORKER-PM10-1587` 的真实 thread 为 `01a0e7ba-b3a0-7223-ae9b-fbc7eb2c456b`，首个非空 turn 为 `01a0e7ba-b477-70f3-b747-8a58a642874d`。实际 assigned cwd 是 `/work/xui/.worktrees/pm10-n06-f10-worker-1587`；启动时干净 detached HEAD `a93219d0ac4065b47b866f805868965c4b4bdf48`，本 task blob `35cccae2f4099f227f9179f803ff69aa93a27a02`。App Server 原 thread/list 可见，实际 `gpt-6-sol/high`、danger-full-access/never，使用 `capi` 自有 HOME/CODEX_HOME/auth。F09 终态文档 `729eae818530820d09414e189a913968f80df9ef` 与工具 `a4fa287de8733f3a7babbd37837d1429a9fcc040` 均为启动 HEAD 祖先；live #1587 OPEN、唯一 #1589 OPEN。

PM 在同一 PR 发布 README-only 启动事实 `57a06234924ba6a9b8d62271d3bac553f32ff154`。Worker 收到原会话指令 `pm10-1587-readme-57a06234` 后从唯一分支 fetch，核仅 `docs/pm/PM10/README.md` 改变，实际读当前任务及依赖段、核 blob `92d24d714240ace8f07e7d0f67e7d670e299fcde`，在干净 detached 树 fast-forward 集成至该 HEAD，并用该指令 ID 回执版本；task 原 blob 当时不变。

实施仅新增 allowlist 中三个 F10 Go 文件并补本节证据。F10 首个 RPC 前核 Node A 的 `false/node_quota`、上下文/provider、同次完整 JSON 中全部 `vless`/`hysteria` 业务入站与 Plan 的稳定 ID/tag/协议一一对应；空成员仍是目标，API 排除。逐项复用 F09 的 `resolveInbound` 预核及 `DisableInbound` 执行，按 Plan 原序返回成功的原样稳定 ID；输入错零调用，首个真实错误保之前成功并以 `%w` 保留 F09/provider/Core/context cause，后项不执行。

Reference 实际读取：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go`、`app/proxyman/inbound/inbound.go`、`main/commands/all/api/inbounds_remove.go`，采用按实际 tag 顺序移除、缺 handler 报错、首错停止；不采用 CLI 默认 endpoint 或从文件猜目标。`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/xray/api.go`、`internal/web/service/inbound_disable.go`、`inbound_traffic_apply.go`、`inbound.go`，采用运行时按 tag 移除机制；不采用 DB enable 变更、失败后继续/重启、吞缺 handler 或其本地额度语义。未复制 Reference 代码。实际生产依赖是本树已交 F09 与 PM08 `internal/node/xray/remove_inbound.go`，没有修改 provider。

验证环境：固定官方 binary `/work/xui/.local/pm08-n04-f07-1524/xray` 为 `Xray 26.7.28 / 5ca6f4b`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/quota -run '^TestDisableNodeTraffic' -count=1 -timeout=180s -v`：PASS，5 个顶层定向测试、0 FAIL/SKIP。真实 F10→F09→生产 PM08 provider→该 Core：两个 VLESS 业务入站调用前认证往返，全部移除后两者新连接失败且 API 响应；另一真实 Core 用预先移除的第二 handler 证明首项成功 ID、第二项 RPC 错误及 API 保留。单测核混合 VLESS/Hysteria、空成员、API 排除、全集预核零调用、稳定 ID 原样/Plan 顺序、首错后项不动及 wrapped cause/context。`gofmt -l` 与 `git diff --check` 均 PASS。

结果只证明当前 Core 的业务 handler 移除，不证明旧连接断开、重建后仍受限、Agent/SSH 端到端或业务 ready。F05 负责完整计划重施加和 ready；完整 Apply/Push/Agent/中心 B 同步仍是后继，PM 独占产品验收与目录、Issue/PR 收口。

PM 在原样集成 Worker 提交后的固定产品 head `a4b9197a09359d74bac7bae2f84af37b5ea24580`、tree `952e8890a619b41916395d9095f80bff69b5862e` [独立验收](https://github.com/wcyws/xui/pull/1589#issuecomment-5868837636)：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=180s -v ./internal/node/quota -run '^TestDisableNodeTraffic'` 为五项 PASS、零 FAIL/SKIP，真实两业务目标禁用/API 保留和真实 Core 首错部分结果均通过。三个产品文件仅为 allowlist，`gofmt -l`、`git diff --check` 无输出。Worker delivery #268 已由 PM 接受；本片 catalog 只更新 F10 六语义字段/实际签名/直接 N06-F09 边及 F09 caller，其他 ID/owner/points 保持。后继缺口仍为 F05 重施加/ready、完整 Apply/Push/Agent 和中心 B 资格同步；Zcode 为 `none`（quota 主线依赖不可投，相关 Reserve 无触发）。
