# N04-F09 — ReplaceHysteriaUsers

## 冻结任务

- Owner PM08；Function [#1552](https://github.com/wcyws/xui/issues/1552)；领域 [tracking #41](https://github.com/wcyws/xui/issues/41)；持续主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm08-n04-f09-hysteria-1552`，原始基线 `aaf954c546c1389408778470df04b1ad3853dde9`；已实际集成 #1554 全局文档 `7c0ca042b7158544f33f7413c2cffd0770765763`。
- 唯一正式 Worker `WORKER-PM08-1552` 由 PM08 独占管理，在 `/work/xui/.worktrees/pm08-n04-f09-worker-1552` 的冻结提交 detached 工作。Worker 经 `PM08-1552` mailbox 收发、回执和交付；入口 `/work/xui/tools/role-mailbox/role-mailbox`，数据库 `/work/xui/.local/role-mailbox/state.sqlite3`。通信规则见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker 不管理 Zcode。

## 接口与调用边

```go
func (p *RuntimeStatusProvider) ReplaceHysteriaUsers(
    ctx context.Context, core ConfiguredCore, filteredConfig []byte,
) (ReplaceHysteriaUsersResult, error)

type ReplaceHysteriaUsersResult struct {
    ConfigReplaced bool
    RuntimeStatus  RuntimeStatus
}
```

- `core.Binary` 是本次 Xray binary；`core.ConfigPath` 是 caller 已绑定固定 `xray.service` 的唯一有效配置文件。caller 独占其本次应用窗口。`filteredConfig` 是从**同次真实配置**生成的完整 Xray JSON：所有 Hysteria 入站的 `settings.clients` 是按当前限制过滤后的**完整**用户集合，其他配置保持。允许完整集合为空。真实 `auth`、`email` 和有值的 `level` 必须来自该配置；F01 Plan/maps 没有 UUID/Flow，也不是认证来源。F09 不筛选用户、不创造凭据。
- 当前 XUI compiler 在 `internal/xraymodel/compiler/inbounds.go` 生成官方 Hysteria2 `settings.clients:[{auth,email}]`。后继 N06-F08 构造完整过滤结果并消费本函数；N06-F05 拥有完整 EnforcementPlan、其他协议重施加和最终 ready 判定。本函数只调用既有 N04-F01 `TestConfig`、N04-F04 `RestartActive`。

## 最短真实链与失败边界

1. 在有效文件同目录写候选，调用现有 `TestConfig(core.Binary, candidatePath)` 一次。检查拒绝时有效文件不变、零重启；原 `TestConfigError` 的结果和底层 cause 经 `errors.As/Is` 可取。候选不是第二套可管理配置。
2. 检查通过后原子替换唯一有效文件，`ConfigReplaced=true`；再调用 `p.RestartActive(ctx)` 至多一次。成功须取得其实际运行状态且 PID 为正。nil error 与正 PID 是下游可消费的 Core 重建事实；本函数不再另设 `CoreRebuilt`、`RestartAttempted` 或额外进程绑定核验。
3. 写入/替换/重启/运行状态失败返回简明阶段和原 cause。替换后的失败以 `ConfigReplaced=true` 告诉 caller 有效文件已变；不自动回滚、重试或创建恢复系统。结果和错误不输出完整配置或认证值。Core 重建后仍须由 N06-F05 重施加全部当前限制，全部成功才业务 ready。

## 允许路径与最小证明

- Worker 只写 `internal/node/xray/replace_hysteria_users.go`、`internal/node/xray/replace_hysteria_users_test.go`、`internal/node/xray/replace_hysteria_users_integration_test.go` 与本任务文件。PM 独占 `docs/pm/PM08/README.md` 和两 catalog 的 **N04-F09 六语义字段**；不改 owner、points、calls/callers、edge 或其他 Function。邻接 provider 确需修改时先给 PM 精确路径/作用，由 PM 沿 Role 链对齐。不得删业务代码。
- 官方 pinned Reference 是 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/hysteria.go`（完整 Clients/Auth/Email/Level）、`proxy/hysteria/server.go`（整组认证）、`main/run.go`（`run -test -c` 检查与实际运行分离）。现有 XUI `test_config.go` 和 `restart_active.go` 是接缝。官方 AddUser/RemoveUser 是参考事实，不扩成本片热 RPC。Reference 在 `/work/xui/reference_projects/Xray-core`；现成 pinned binary `/work/xui/.local/pm08-n04-f07-1524/xray` 可只读使用。
- 核心证明是一条**真实官方 Core** 的用户认证与 payload 往返前后变化，覆盖保留/移除/新增的完整集合及未请求配置保持；再证明官方配置检查失败时有效文件和旧 Core 保持、零重启。受控命令环境只证明一次检查、至多一次重启及必要失败传播，须标明它并非生产 systemd。做必要编译和针对性回归；不做 OS/systemctl/status/proc/清理失败穷举矩阵，也不追覆盖率。
- 不实现 N06-F08/F05/F09/F10、上层 Apply/Agent/策略/账本、其他协议重施加或完整恢复。关键产品/ownership 冲突或未授权删除沿 Worker→PM→Supervisor 处理；普通技术按 Reference 和现有代码自主完成。

## Worker 实施与证据

- `ReplaceHysteriaUsers` 在有效文件同目录写候选，保留原访问模式；只调用一次 `TestConfig`。检查通过才原子替换文件并调用一次 `RestartActive`，成功返回其正 PID 状态。检查错误经 `TestConfigError` 保留官方结果和底层 cause；替换后失败带 `ConfigReplaced=true`。本函数不修改用户集合、策略、账本或运行 revision。
- 官方 Reference `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 已读 `infra/conf/hysteria.go`、`proxy/hysteria/server.go`、`proxy/hysteria/account/config.go`、`main/run.go` 及 Hysteria transport/TLS 配置路径：`clients` 成为完整认证集合，`auth` 判定用户，`run -test -c` 只检查而不启动服务。采用完整配置检查后替换与重启；未采用官方 AddUser/RemoveUser 热接口，因为本片 caller 给的是整组过滤结果。
- 固定官方 Xray `26.7.28/5ca6f4b` 的单条集成测试以同一完整配置中的 `auth/email/level` 生成前后两份过滤配置：保留用户前后认证与 payload 往返、移除用户前成功后失败、新增用户前失败后成功；未请求 Hysteria 入站及 VLESS 身份前后仍可往返，其他 JSON 配置相同。官方检查拒绝后有效文件字节和已运行 Core PID 保持、零重启，原允许用户继续往返。测试仅以本地脚本控制 `systemctl` 命令和临时进程；这证明真实 Core 行为，不是生产 systemd 部署证明。
- 受控命令定向测试证明一次检查、检查拒绝零重启、替换后仅一次重启调用及原 `systemctl` 退出 cause 保留。命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/xray -run '^(TestReplaceHysteriaUsers|TestRuntimeStatusProviderRestartActive|TestTestConfig)' -count=1 -v`；10 个顶层测试 PASS、0 FAIL、0 SKIP。`gofmt` 与 `git diff --check` 通过。
- 交接 N06-F08：输入须为同次真实配置的完整 JSON，全部 Hysteria `settings.clients` 已按当前限制过滤；`err==nil` 且 `RuntimeStatus.PID>0` 才表示本次 Core 已重建，`ConfigReplaced=true` 加错误表示有效文件已换但运行未确认。N06-F05 在重建后重施加全部当前限制才可报告业务 ready；两后继当前仍未实现。
- PM 在唯一 PR 固定产品 head `e2c24126c505f363c9f864c7216cd3f8d0585cf0` 独立核三 Go/任务 blobs 与 Worker `81349004` 相同，并定向重跑官方 pinned Xray 的真实认证/payload、检查拒绝保旧/零重启及原重启 cause 三项测试：3 PASS、0 FAIL、0 SKIP。七个允许路径、catalog 534 行仅 N04-F09 六语义字段、`gofmt -l` 与 `git diff --check` 均通过；[固定验收记录](https://github.com/wcyws/xui/pull/1555#issuecomment-5857332175)。#1561 全局要求已由 PM 与 Worker 实际读入/集成，Worker delivery #200；真实产品能力仍止于本 provider。
