# PM08 N06-F09 前置：RemoveInbound 生产 provider — #1575

## 冻结范围

这是 PM10 N06-F09 `DisableInbound`（[#1572](https://github.com/wcyws/xui/issues/1572)）的最小生产 provider 前置，tracking [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。本片不新增 catalog Function ID/点数，不迁移 N06-F09 永久 ownership；PM08 只交 Xray runtime provider，PM10 继续拥有目标选择、同次配置映射和 quota 消费者。

唯一产品分支 `codex/pm08-remove-inbound-1575`，assigned cwd `/home/capi/.codex/worktrees/inbound-provider/xui`，冻结基线为 `56c1612d3612f5d48f305e7b0b4ad3c78d2881de`。直接上级为 `SUPERVISOR` / thread `01a0e69c-4a25-7113-a5c5-f6cf4e537b65`；PM 为 `PM08-1575` / thread `01a0e6a9-59f2-7602-a77b-3b7a40b6c3d3`。Worker 由 PM08 独占创建、指导、验收、合并和收口。

## 生产接口合同

在现有 `UserProvider` 上新增：

```go
func (p *UserProvider) RemoveInbound(ctx context.Context, actualTag string) error
```

- `NewUserProvider(endpoint)` 继续接收 caller 显式提供的当前 Core API endpoint；provider 不读取配置、环境、CLI 或默认地址。
- 方法使用 caller 的 `context.Context`，向官方 `HandlerService.RemoveInbound` 发**一次**请求，request 只携带实际 Xray inbound tag。
- 成功只表示 pinned Xray 当前运行时移除了该 tag 对应的 handler。provider 不修改配置文件，不 stop/restart Core，不写 policy、账本或 runtime state，不实现恢复、重试、fallback 或完整 enforcement。
- dial、RPC 和 context 失败返回带 `function=RemoveInbound`、endpoint、phase 的错误，并用 `%w` 保留真实 cause；未知 tag 必须保留 Core 错误，不能转成成功。
- 目标识别、稳定 `InboundID` 到最终 `XrayTag`/protocol 的映射及 API 入站排除由 PM10 caller 负责。PM08 不接收 display name、UUID、Hysteria auth 或计划对象。

PM10 冻结的直接消费 seam 为 `InboundRemover.RemoveInbound(context.Context, string) error`；其 `DisableInbound` 从同次 `EnforcementPlan` 与完整 Xray JSON 得到唯一业务 `vless`/`hysteria` tag 后只调用一次。provider 交付后，PM10 在 #1572/#1575 直接记录实际签名和消费关系，不由本片改 quota 代码或伪造新 Function edge。

## 允许路径与明确不做

唯一 Worker 可修改：

1. `internal/node/xray/remove_inbound.go`
2. `internal/node/xray/remove_inbound_test.go`
3. `internal/node/xray/remove_inbound_integration_test.go`
4. `internal/node/xray/handler/command/command.proto`
5. `internal/node/xray/handler/command/command.pb.go`
6. `internal/node/xray/handler/command/command_grpc.pb.go`
7. 本任务文件（仅补实施、验证、Reference、版本取得和收口证据）

PM08 可在产品收口时更新 `docs/pm/PM08/README.md` 的本片 current 状态；不改 `go.mod`/`go.sum`、catalog、PM10 产品/文档、quota consumer、N04-F07/F08/F09 既有语义、Apply/Agent、schema/migration、策略/账本/运行状态或其他业务代码。不得删除业务代码、fallback 或兼容流程；若发现必须删除的业务代码，沿 PM→Supervisor 先说明作用、原因和影响。

## Reference 与实际 provider

实施前必须从只读 checkout `/work/xui/reference_projects/Xray-core` 实读官方 pinned commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：

- `app/proxyman/command/command.proto`：`RemoveInboundRequest{tag = 1}`、空 response 及 `HandlerService.RemoveInbound`；
- `app/proxyman/command/command.go`：`handlerServer.RemoveInbound` 直接调用 `inbound.Manager.RemoveHandler(ctx, request.Tag)`；
- `app/proxyman/inbound/inbound.go`：按 tag 删除 handler 的运行时语义和未知 tag 错误；
- `main/commands/all/api/inbounds_remove.go`：官方 CLI 仅作调用流程对照，不采用其默认 endpoint、配置文件读取或多 tag 计数流程。

同时实读 XUI 当前 `internal/node/xray/{add_vless_user.go,remove_vless_user.go,replace_hysteria_users.go}` 及现有 command/typed-message provider。采用现有显式 endpoint、阻塞 gRPC dial、caller context、一次 RPC 和 `%w` cause 风格；不复用 `AlterInbound` 用户操作承载入站删除，不把 N04-F09 Hysteria 集合替换当作通用入站删除，也不引入 Xray Go module。

Pinned binary `/work/xui/.local/pm08-n04-f07-1524/xray` 必须在真实测试前核验 `Xray 26.7.28 ... 5ca6f4b` 与 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；不得删除或重造共享 binary/reference。

## 最小完成证明

必要证明是生产 Go provider → pinned official Xray：

1. 真实运行配置至少含目标业务入站、另一业务控制入站和 API inbound；调用前目标与控制业务均可建立新连接/认证并完成最小 payload 往返，API 可响应。
2. `RemoveInbound(ctx, targetTag)` 成功后，目标 handler 被 Core 删除，目标新连接/认证失败；控制业务入站仍可用，API 仍可响应。
3. 生产 provider 发送的 request tag、官方 method path、未知 tag 的真实 Core cause、取消 context 和一次调用由定向测试核实；既有 Add/RemoveUser 定向回归继续通过。
4. `command.pb.go`、`command_grpc.pb.go` 必须由提交的 `command.proto` 再生并逐字节一致；`gofmt` 与 `git diff --check` 通过。

测试只覆盖上述核心转变及受影响回归，不增加完整错误矩阵、全量测试、安全专项、restart/recovery 或 quota enforcement 证明。CLI 查询可以辅助观察 Core，但不能替代生产 provider→Core 证据。

## Worker 启动与通信

Worker 使用 [DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、`danger-full-access/never`、capi 自有环境，从本冻结提交分配项目 `.worktrees/` 中干净 detached 工作树；消息箱标识 `WORKER-PM08-1575`，直接上级 `PM08-1575`，共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，通信入口 `/work/xui/tools/role-mailbox/role-mailbox`。启动先按 `docs/README.md` 唯一链核实际 cwd/HEAD/模型/权限、本文 allowlist 和文档版本，随后报告 status；新文档版本须 fetch/read/集成后回执。Worker 不读、管理或等待 Zcode，不启动父任务。

Worker 交付必须包含干净产品 commit、实际修改路径、Reference commit/files 与采用边界、真实 Core 命令和 PASS/FAIL/SKIP、生成文件再生证明、未完成边界，然后自然 `completed/error=null/final`。PM08 在固定产品 head 独立复核代码、调用链、allowlist 和真实 Core 证据后接受、创建唯一 PR、合并 Issue/#41，并完成 PM10 接口交接、Worker 归档和资源收口。

## 实施与验收证据

Worker 生命周期核验（2026-09-28）：PM 从冻结 `b8cdd41d5f7a4a7d74e01c345a3aee985e59bbd4` 分配唯一干净 detached 工作树 `/home/capi/.codex/worktrees/inbound-provider/.worktrees/pm08-n06-f09-worker-1575`。首次创建回包返回 thread `01a0e6be-cfd7-70c3-a5a8-3c0b0071224e`，但定向 `thread/read` 为 `notLoaded`、`turns=[]`、无 environments/rollout；直接 `turn/start` 返回 `-32600 thread not found`，`thread/resume` 返回 `no rollout found`，`thread/turns/list` 返回 `invalid paginated history lineage: missing source rollout`，对应 session 文件不存在，因此该对象从未有非空 turn 或执行，不伪称完成或归档。

在上述原对象明确未物化后，PM 又以分离的 `role-mailbox rpc` CLI 创建了 R2；这是偏离 current DELIVERY“请求失败或结果不明保留原请求、禁止重复新建/另派替代”的本次操作事实，不能写成规则允许的流程。上级随后明确禁止继续创建第三对象或以新对象赌成功；因 R2 已实际落盘、已有非空 turn 和产品工作，保留其成果并不打断。R2 创建回包为 thread `01a0e6c3-3112-7e32-bc7d-67eece5aa459`，实际 `gpt-6-sol/high`、`danger-full-access/never`、cwd/HEAD 正确；非空 turn `01a0e6c6-c5c4-7972-a751-5281eea55d47` 已启动，`thread/read`、`thread/turns/list` 与 App Server cwd 列表可见，随后自然完成并交付。消息箱角色 `WORKER-PM08-1575-R2` 仅记录这一既有物化对象；未创建第三对象。

PM fixed-head 验收与交付（2026-09-28）：Worker 产品提交 `fd196d886ea1689f5f93be934a5a7e0445e0dd68` 已原样集成到 PM 分支 `caad31ee2201a53b38a4ccfdfe8c4a2c5f42ca08`，delivery `249` 已由 PM 接受，消息箱 Worker state 为 `accepted`。PM 在固定 head 独立复核 allowlist、调用链和真实证据：`go test ./internal/node/xray/... -count=1` PASS；`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/xray -run '^(TestAddVLESSUserAgainstPinnedXray|TestRemoveVLESSUserAgainstPinnedXray|TestUserProviderRemoveInboundAgainstPinnedXray)$' -count=1 -v` 三项 PASS、0 FAIL/SKIP；生成文件由提交 proto 用 `protoc 33.5`、`protoc-gen-go v1.36.11`、`protoc-gen-go-grpc v1.6.0` 再生并逐字节 `cmp` PASS，`gofmt`/`git diff --check` PASS。产品交付仍仅是 PM08 provider；PM10 consumer、F05/F10/Apply/Agent、策略/账本/runtime state 与完整 enforcement 不在本片。

## Worker 实施与验证（2026-09-28）

- 在 `internal/node/xray/remove_inbound.go` 为现有 `UserProvider` 实现 `RemoveInbound(context.Context, actualTag string) error`：使用 caller 显式 endpoint/context，以一次阻塞 gRPC dial 加一次官方 `HandlerService.RemoveInbound` RPC 发送 `RemoveInboundRequest{tag=actualTag}`；dial、RPC 与 context 失败均带 `function=RemoveInbound`、endpoint、phase 并以 `%w` 保留 cause。未修改配置、Core 进程、策略/账本/runtime state，也未加入重试、恢复、fallback 或目标识别。
- 实读 Reference `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`app/proxyman/command/{command.proto,command.go}`、`app/proxyman/inbound/inbound.go`、`main/commands/all/api/inbounds_remove.go`；采用官方 request 字段/服务方法与按 tag 删除 handler 语义，不采用 CLI 默认 endpoint、配置读取、多 tag 计数或 `AlterInbound`。
- pinned binary `/work/xui/.local/pm08-n04-f07-1524/xray` 实核为 `Xray 26.7.28 ... 5ca6f4b`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。
- `command.pb.go` 与 `command_grpc.pb.go` 由提交的 `command.proto` 用 `protoc 33.5`、`protoc-gen-go v1.36.11`、`protoc-gen-go-grpc v1.6.0` 再生；临时目录逐字节 `cmp` 两文件均 PASS。`gofmt -l` 无输出，`git diff --check` PASS。
- 定向 seam 与既有回归：`go test ./internal/node/xray/... -count=1` PASS（未设置 `XRAY_BINARY` 的可选 pinned-Core 测试按设计 SKIP）；`TestUserProviderRemoveInbound*`、既有 AddVLESSUser/RemoveVLESSUser seam 均 PASS。真实 Core 命令 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/xray -run '^(TestAddVLESSUserAgainstPinnedXray|TestRemoveVLESSUserAgainstPinnedXray|TestUserProviderRemoveInboundAgainstPinnedXray)$' -count=1 -v` 三项 PASS、0 FAIL/SKIP：目标业务入站移除后新认证失败，控制业务入站 payload 往返继续成功，API `lsi` 仍响应；未知 tag 保留 pinned Core cause `common: not enough information for making a decision`，取消 context 保留 `context.Canceled`。
- Worker 交付仍止于 PM08 provider；PM10 目标选择、同次配置映射、quota consumer、F05/F10/Apply/Agent、策略/账本/runtime state 及完整 enforcement 不在本片。
