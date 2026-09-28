# N07-F04 运行用户读取必要子片（#1612）

## 冻结任务

正式 owner `PM08-1612`，直属 `SUPERVISOR`；唯一产品分支 `codex/pm08-n07-f04-runtime-users-1612`，tracking [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。实际起点 `2e79a683519e46659838a34e3b750f809ba5954b` 已包含全局 #1613 四文档；本分支又实际 fast-forward 集成 #1615 未合并两文档 `8cae133efc8388a3e230ea5bb09cee0cd5177458`。唯一 Worker `WORKER-PM08-1612` 由 PM 从本文件的发布冻结提交分配干净 detached `/work/xui/.worktrees/pm08-n07-f04-runtime-users-worker-1612`；实际提交与 thread/turn 回执启动后补记。

本片关联 N07-F04 的 Apply 运行观测必要子能力，直接后继是 PM10 N06-F05。它是一个不可再拆的薄 adapter 组：官方 HandlerService 窄 protobuf wire、两个生成客户端文件与同包只读 provider 必须一起编译。**不新建 Function ID**，不改 N04-F05 `GetRuntimeStatus` 的 PID/RSS/StartedAt/ExitStatus 进程快照或 boot 含义。#1607 的纯有效配置准备、#1594 的原始 Bundle 来源及已交可调用 F05 保持；本片不声称完整 Apply、F05 预过滤/混合重建消费或业务 ready。

## 输入、输出与直接调用

在现有 `internal/node/xray` 的 `UserProvider` 上新增：

```go
func (p *UserProvider) GetInboundUserEmails(ctx context.Context, actualTag string) ([]string, error)
```

caller 用既有 `NewUserProvider(actualAPIEndpoint)` 显式传实际 Xray API `host:port`，再传自己的 context 和**当前运行配置的实际入站 tag**；provider 不读取 Agent 配置、Bundle、Plan、文件或状态。沿既有 provider 模式用该 context 阻塞拨号，再向固定官方 `xray.app.proxyman.command.HandlerService.GetInboundUsers` 发送**一次** `GetInboundUserRequest{tag: actualTag}`，`email` 留空以读取该入站**全体**当前用户。仅把响应中每个 `xray.common.protocol.User.email` 原样逐个投影到 `[]string`；不输出、记录或推导 `account`、UUID、auth、level，也不排序、去重、大小写转换或裁剪身份。顺序不作产品保证；合法零用户返回非 nil 的空切片和 nil error。

官方 wire 的请求 `tag=1,email=2`、响应 `repeated xray.common.protocol.User users=1` 与同名 RPC 只加到本地窄 `handler/command/command.proto`，其余已有方法/字段号保持。现有 `handler/protocol.User` 已有官方 email/account 字段，不改它或引入 Xray Go module。`GetInboundUsers` 仅查询实际 handler；不存在 tag、拨号或 RPC 错误以带 endpoint/function/phase 的 `%w` 包装保真实 cause，context 取消/截止同样可被 `errors.Is` 识别。未知 tag 不能当合法空集；不为理论异常加额外校验、重试或 fallback。

直接 provider 是固定官方 Xray `HandlerService`，VLESS/Hysteria 的 `UserManager.GetUsers` 都返回当前运行用户。直接后继 PM10 N06-F05 消费原样身份与同次 Plan/有效配置比较，决定其预过滤后动作与报告；本 reader 自己不做策略决定、运行身份配对、锁或窗口管理。后继 caller 仍须在独占应用窗口把同版 revision/Core/原始完整配置/F01 Plan/实际 API endpoint 与运行代配对；原始 Bundle 仍是认证来源，PID/boot 与本读取单独均不证明完整 ready。跨 PM 接口按 #715 交接，不在本片改 quota/deploy。

## Worker 精确 allowlist 与最小证明

Worker 只可新增/修改以下精确路径；PM 独占 `docs/pm/PM08/README.md`、Issue/tracking、唯一 PR、产品验收/合并与下游交接：

1. `internal/node/xray/get_inbound_user_emails.go`
2. `internal/node/xray/get_inbound_user_emails_test.go`
3. `internal/node/xray/get_inbound_user_emails_integration_test.go`
4. `internal/node/xray/handler/command/command.proto`
5. `internal/node/xray/handler/command/command.pb.go`
6. `internal/node/xray/handler/command/command_grpc.pb.go`
7. `docs/pm/PM08/workers/n07-f04-runtime-users-1612.md`（仅补实际实施/Reference/验证证据）

现有 Xray provider/RuntimeStatus、PM10 quota、PM08 deploy、shared、Agent/IPC、schema/migration、`go.mod/go.sum`、global docs/catalog 均只读；不删除业务或 fallback。变更范围有实际冲突时先给 PM 精确路径/影响，产品或 ownership 冲突由 PM→SUPERVISOR 沿原链纠正。

最小真实证明使用既有测试 harness 与固定官方 Xray `26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，本地二进制 `/work/xui/.local/pm08-n04-f07-1524/xray` 已核 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。生产 provider→真实 Core：读到 VLESS 与 Hysteria 当前原样 email；真实 Core 用户变化后读到新集合与合法空集合，读取前后目标和对照入站用户保持；未知 tag 保官方错误 cause，取消 context 保 cause。变化由测试中的实际 Core 动作/重建造成，**reader 自身只读**。可复用既有 VLESS/Hysteria 进程、API、证书及临时配置 helper；必要定向测试、proto 再生与逐字节比对、`gofmt`/`git diff --check` 即足够，不重跑 #1608/F01 全链、覆盖率或额外安全矩阵。Worker 交付干净提交、路径、真实命令与 PASS/FAIL/SKIP、错误 cause、生成物、Reference 取舍和剩余边界；PM 在固定产品 head 独立验收。

## Reference、启动与通信

PM 实读固定 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:125-146`、`command.proto:48-55,95`、`proxy/vless/inbound/inbound.go:250-263`、`proxy/hysteria/server.go:58-80`，并核 `common/protocol/user.go:38-47`、两协议 validator `GetAll`。采用官方按 tag 查询全体、原样 email 与未知 handler 真错；不采用响应里的认证账号、官方 CLI 默认 endpoint/配置读取、计数替代身份、缓存或把不存在的用户吞作成功。Worker 实施前再定向读适用源码与本地 provider/consumer，记录自己的采用/不采用依据；已完成的 [#1604 跨域结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)只作必要前提，不重做 Reviewer。

Worker 从实际 assigned cwd 的 `docs/README.md` 唯一链完整读 `USER_REQUIREMENTS`/`DELIVERY`，以本文件为 route；按本任务取 PRODUCT 中心保存与节点应用/两层流量与限制/Core 扩展、ARCHITECTURE 总体/Node/单配置/依赖、catalog N07-F04/N04-F05/N06-F05 与直接调用边、REFERENCES及实际源码；按动作读 GITHUB 和 CODEX_ROLE_WORKFLOW 通信/交付。没有其他必展开历史；不读/管理/等待 Zcode。首次核本人 `gpt-6-sol/high`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/auth、detached cwd/HEAD/文档 blob、真实 thread/非空 turn/独立列表可见，然后向 PM 报 status。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`，本人 `WORKER-PM08-1612`、直属 `PM08-1612`、上级 `SUPERVISOR`；收发/ack/report/delivered 只按 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑`，不启动父 turn。PM 发布相关文档新版本后，Worker fetch/read/实际集成并回执路径、commit/blob；自然 final 后 PM 验收、归档与回收。

## 实施与验收证据

待唯一 Worker 实际交付及 PM 固定产品验收后填写。
