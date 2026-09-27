# N04-F09 — ReplaceHysteriaUsers

## 冻结任务

- Owner PM08；Function [#1552](https://github.com/wcyws/xui/issues/1552)；领域 [tracking #41](https://github.com/wcyws/xui/issues/41)；持续主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm08-n04-f09-hysteria-1552`，基线 `aaf954c546c1389408778470df04b1ad3853dde9`；已取得 #1554 全局文档 `7c0ca042b7158544f33f7413c2cffd0770765763`，冻结提交及 PR 由 PM 发布。
- 正式 Worker `WORKER-PM08-1552` 由 PM08 独占管理。分配路径 `/work/xui/.worktrees/pm08-n04-f09-worker-1552`，在冻结提交 detached 启动；启动时由 PM 核并补记实际 thread/turn/model/effort/权限、HEAD 和版本取得。
- Worker 自己的 mailbox 为 `WORKER-PM08-1552`，直接上级 `PM08-1552`；统一消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`。通信、阶段报告、交付与回执见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次启动从 [docs/README](../../../README.md) 的唯一链进入；Role 规则只见 [DELIVERY](../../../core/DELIVERY.md)。Worker 不读取、管理或等待 Zcode。

## 签名与调用边

```go
func (p *RuntimeStatusProvider) ReplaceHysteriaUsers(
    ctx context.Context, core ConfiguredCore, filteredConfig []byte,
) (ReplaceHysteriaUsersResult, error)

type ReplaceHysteriaUsersResult struct {
    TestResult       TestResult
    ConfigReplaced   bool
    RestartAttempted bool
    RuntimeStatus    RuntimeStatus
    CoreRebuilt      bool
}
```

- `core.Binary` 是本次实际官方 Xray binary，`core.ConfigPath` 是已绑定 `xray.service` 的唯一有效配置文件。调用方独占该文件的本次应用窗口。`filteredConfig` 是从同次真实配置生成的**完整 Xray JSON**，只把所有 Hysteria 入站 `settings.clients` 换成按当前限制过滤后的**完整**用户集合；保留未请求的入站、其他协议、路由、TLS、统计及其他配置。允许某个入站的完整集合为空数组。真实 `auth`、`email` 和有值的 `level` 来自同次配置，不能从 F01 Plan、七字段 maps、展示 email 或位置推导。F09 不计算资格、不筛选用户、不创造凭据。
- 当前 XUI 编译器在 `internal/xraymodel/compiler/inbounds.go` 为 Hysteria2 生成官方 `protocol:"hysteria"`、`settings.version:2`、`settings.clients:[{auth,email}]`。后继 N06-F08 是本函数直接 caller，负责构造上述完整过滤结果和处理其错误/重建事实；N06-F05 拥有完整 EnforcementPlan、其他协议重施加及最终 ready 判定。现有 N04-F01 `TestConfig`、N04-F04 `RestartActive`/N04-F05 状态观察是本函数仅有的调用边，不修改它们。

## 行为与失败结果

1. 在有效配置同目录建立临时 JSON 候选，写入 `filteredConfig`，保留当前有效文件的访问模式。对候选调用现有 `TestConfig(core.Binary, candidatePath)` **恰好一次**。检查失败返回原 `TestResult` 和可 `errors.Is/As/Unwrap` 的原 cause；有效文件字节不变，不调用重启。候选不作为第二套可管理配置。
2. 检查成功后以同目录原子替换唯一有效文件，`ConfigReplaced=true` 仅表示文件已换。文件创建/写入/替换失败保留实际 OS cause，不重启。候选清理不留下可选配置。此函数不写策略、账本、运行 revision 或额外状态。
3. 文件替换成功后调用 `p.RestartActive(ctx)` **至多一次**，再利用其状态及现有 `verifyStartedProcess` 核实际正 PID、binary 与单配置 argv 绑定；只有观察确认时 `CoreRebuilt=true`。`RestartAttempted` 在调用前置 true，`RuntimeStatus` 保留已取得的快照。restart/status/进程核验失败均带阶段并 `%w` 保留原 cause；不能把 systemctl 接受或文件替换称为业务 ready。失败后不做第二次重启、自动回滚、恢复系统或补写执行报告；调用方收到真实阶段后处理。
4. 成功只表示本次过滤后 Core 配置经官方检查、有效文件替换、一次重启与进程绑定观察；**不表示**其他协议限制已重施加、配额全链或上层 Apply 成功。F08/F05 后继须在 Core 重建后重新施加完整当前限制，全部成功才业务就绪。

错误上下文标出 `ReplaceHysteriaUsers` 的 `read/write/check/replace/restart/observe` 实际阶段，不把包含凭据的配置字节或认证值写进错误/日志/公开证据。`TestConfig` 当前不接收 context；本函数复用其现有签名，`ctx` 用于 RestartActive/运行观察，不为此改邻接 provider。

## 允许路径与最小证明

- Worker 仅写 `internal/node/xray/replace_hysteria_users.go`、`internal/node/xray/replace_hysteria_users_test.go`、`internal/node/xray/replace_hysteria_users_integration_test.go` 和本任务文件。PM 独占更新 `docs/pm/PM08/README.md`，以及 `docs/catalog/active_function_ownership.csv`、`docs/catalog/FUNCTION_CONTRACTS.md` 中 **仅 N04-F09 六语义字段**；不得改 534 行身份、owner、points、calls/callers、edge 或其他 Function。邻接 provider 确有必要变更时先给 PM 精确路径/作用，PM 沿 PM→Supervisor 对齐后再动。
- 官方 pinned Reference：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/hysteria.go`（Version2、Users/Clients、Auth/Email/Level）、`proxy/hysteria/server.go` 与 `proxy/hysteria/account/config.go`（整组用户建 validator/真实认证）、`main/run.go`（`run -test -c` 不启动服务，运行路径另行启动）。XUI 采用完整配置检查后替换/重启；虽然官方 Hysteria Server 有 AddUser/RemoveUser，本片不改为热 RPC，也不引入协议新 API、CLI 或新 Core adapter。Reference 位于 `/work/xui/reference_projects/Xray-core`，只读时如遇信任提示仅用精确 `git -c safe.directory=/work/xui/reference_projects/Xray-core`。现成 pinned binary `/work/xui/.local/pm08-n04-f07-1524/xray` 已核 v26.7.28/5ca6f4b，可只读运行，不更动原资源。
- 最小证明：以同次真实 Xray 配置中的 Auth/Email 为来源，官方 pinned Xray 对完整保留/移除/新增 Hysteria 用户集合做更新前后**认证和 payload 往返**，检查未请求配置与其他身份保持；真实官方检查拒绝时有效文件与旧 Core 继续、零重启。用受控命令环境精确证明一次 TestConfig、至多一次 RestartActive、文件阶段、真实 OS/systemctl/status/proc cause 和结果标记；明确写明受控 systemd 不等于生产 systemd 部署证明。只做定向 Go 测试、gofmt 与 diff-check，不扩专项矩阵。
- 不实现 N06-F08/F05/F09/F10、上层 Apply/Prepare/Push、Agent、策略/账本迁移、其他协议恢复或完整失败恢复；不删业务代码。无获准的额外未完成债。关键产品/ownership 冲突或未授权删除由 Worker→PM→Supervisor 上报，普通技术按 Reference 与现有代码自主完成。

Worker 交付时提供提交 SHA、实际路径、定向命令与 PASS/FAIL/SKIP、真实 Core/受控命令边界及遗留；用 mailbox `report delivered` 并自然 final。PM 在唯一 PR fixed head 独立验收、合并、tracking/下游和 Worker 资源收口。
