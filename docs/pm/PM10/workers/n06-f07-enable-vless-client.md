# N06-F07 EnableVLESSClient — #1530

## 冻结任务与直接依赖

唯一 Function 为 **N06-F07**，integrating PM 为 `PM10-1530`，直接上级 `SUPERVISOR`。来源 [#1530](https://github.com/wcyws/xui/issues/1530)，领域 [#715](https://github.com/wcyws/xui/issues/715)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm10-n06-f07-enable-vless-1530`，原基线 `9cd1441defe65fe7c5d8d16e40cfa332bd839f31`。本分支已实际读取全局 STATUS 文档 `7dce882d381580d37966bdc44c9a619955117b72` 并快进集成 `origin/main` 的 `f37f2b614a02a6325122fd034902dd288074e7c7`；`docs/core/STATUS.md` blob 为 `c1d4514abe9f2afcbb90fc7f2a21d36a18c9186e`。

目标是交付可由后继 N06-F05 调用的 Node quota 热添加消费者，真实调用已交 PM08 `xray.NewUserProvider(endpoint).AddVLESSUser(ctx, tag, xray.VLESSUser{UUID, CoreEmail, Flow})`。N04-F07 已由 [#1527](https://github.com/wcyws/xui/pull/1527) 交付并在固定产品 head `bb3cd3e7` 通过官方 Xray 验收；同领域 N06-F06 的真实移除消费者已由 [#1205](https://github.com/wcyws/xui/pull/1205) 交付。本片不重复 provider 或移除业务，无获准未完成债。

## 最短生产接口与行为

```go
type VLESSClientEnableTarget struct {
    InboundTag string
    User       xray.VLESSUser
}

func EnableVLESSClient(ctx context.Context, provider *xray.UserProvider, targets []VLESSClientEnableTarget) error
```

caller 绑定实际运行 Core 的 loopback endpoint 构造 `provider`，并按实际配置逐目标给出入站 tag、VLESS UUID、Core 统计身份 `CoreEmail`、该入站实际 `Flow` 和 context。`User` 三字段原样交给 N04-F07；本函数不查询、推导、转换或保存认证材料。XUI 的 `GlobalClient.VLESSUUID` 是全局身份，`inbound.BuildVLESSInboundIR` 的 `Flow` 却取各入站 `ProtocolConfig`，所以每个目标独立携带 `User`，不得把一个入站的 Flow 套到其他入站。已交 F01 Plan 与七字段 policy maps 均没有 UUID/Flow；它们只供后继 caller 定目标和决定，不是本函数的凭据来源。

非空 `targets` 按输入顺序每项调用一次真实 `provider.AddVLESSUser(ctx, target.InboundTag, target.User)`。首个失败立即返回带失败 `inbound_tag` 的错误，并以 `%w` 保留 provider/Core/context cause；先前成功添加保留，后续目标不执行。不回滚、重试、重启、fallback 或预读 Core；不去重、不补默认 Flow/身份。空目标报错，避免无动作被当作恢复成功。非空目标全部调用成功才返回 nil；nil 只表示给定热添加完成，不表示运行 Core 与映射已配对、N06-F05 全计划执行或 Apply/限制确认。错误不打印 UUID 或其他认证材料。

本片不改 N06-F06、F05/F08/F09/F10、PM08 provider、凭据解析器、Core/maps 配对、上层 Apply/Agent、DB/资格/账本、F12 同步、旧四字段 collection 链；不新增 policyID、第二 truth、事务或未完成债。未授权删除任何业务代码。

## Worker 精确 allowlist

唯一正式 Worker 标识 `WORKER-PM10-1530`；PM 将从含本合同的冻结提交分配 `/work/xui/.worktrees/pm10-n06-f07-worker-1530` 的干净 detached 工作树，保留唯一产品分支/PR 给 PM。Worker 只可新增下列三个产品文件，并在本任务文件的实施证据段填写真实提交与验证：

1. `internal/node/quota/enable_vless_client.go`
2. `internal/node/quota/enable_vless_client_test.go`
3. `internal/node/quota/enable_vless_client_integration_test.go`
4. `docs/pm/PM10/workers/n06-f07-enable-vless-client.md`（仅实施与验证证据）

PM 独占 `docs/pm/PM10/README.md`、两份 active catalog、Issue/tracking、唯一 PR、固定 head 验收/合并及生命周期。Worker 不改现有 F06 文件、其他产品路径、共享合同、go.mod/go.sum 或全局文档；需要范围外修改时先给 PM 具体原因与影响，真实产品/ownership/删除冲突由 PM→Supervisor。Worker 不读或管理 Zcode。

## 最小真实证明

在官方固定 Xray `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 临时进程上，用本函数和生产 Go `UserProvider` 做一次实际多目标添加。已核项目二进制 `/work/xui/.local/pm08-n04-f07-1524/xray` 的 `version` 为 `26.7.28 / 5ca6f4b`、SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。测试先证明目标在请求入站无法新认证及到达测试 echo，再添加到两个显式入站，随后检查两个入站实际 Core 用户状态和目标 UUID 新认证/原 payload 往返；未请求入站无目标且不能认证，原控制用户前后仍可认证/往返。官方 CLI 可只查询 Core 用户，不能替代消费者执行添加。可复用既有 Xray 测试的临时进程、VLESS round-trip 和 echo 思路，只在本 allowlist 文件落测试。

同一真实 Core 用另一个用户和 `[有效目标 A, 不存在的 tag, 有效目标 B]` 证明首项实际成功、第二项真实 Core 失败且原 gRPC cause/失败 tag 保留、第三项未执行；前项不回滚，控制目标不变。预取消或在途取消的 context 必须保 `errors.Is(err, context.Canceled)`，不能返回成功；对应未执行目标保持。空目标报错。若用测试 gRPC server 精确证明逐项 User/Flow 原样与取消时序，只作辅助，不能代替上述真实 quota→生产 provider→官方 Core 证据。已有 N04-F07 provider 的 wire/Flow 证明可以引用，PM 仍在本片固定 head 独立重跑消费者的真实证据。

定向命令起点：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/quota -run '^TestEnableVLESSClient' -count=1 -timeout=60s -v
```

报告实际测试数量、PASS/FAIL/SKIP，确保官方集成测试未 SKIP；核新增 Go 文件的 gofmt 及 `git diff --check`。不做全仓覆盖矩阵、systemd/Agent、F05/Apply 终验。

## Reference 实读与取舍

PM 已核只读 `/work/xui/reference_projects/Xray-core` 真实 HEAD 为 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，定向实读 `app/proxyman/command/{command.proto,command.go}`、`common/protocol/{user.proto,user.go}`、`proxy/vless/{account.proto,account.go,validator.go,inbound/inbound.go}`、`infra/conf/vless.go` 与 `main/commands/all/api/inbound_user_add.go`。官方 `AlterInbound(tag, AddUserOperation(User))` 只改指定 handler；VLESS validator 按 email/UUID 保存并把重复、缺 handler 和坏账号作为真实错误。官方 CLI 从配置读用户后逐项打印成功数且继续处理错误，本消费者不采用它的配置读取、默认 endpoint 或吞错计数。XUI 实读 `internal/node/xray/add_vless_user.go`、`internal/node/quota/disable_vless_client.go`、`internal/xraymodel/inbound/vless.go`、`internal/xraymodel/compiler/inbounds.go` 和 `internal/controller/clients/types.go`：采用 F06 的明确目标顺序/首错边界、已交 Add provider 的 context/实际 endpoint 和逐目标真实 UUID/CoreEmail/Flow；不复制官方业务实现或新增 Xray Go module。Worker 实施前复核上述适用源码及本冻结版本。

## 启动、同步与交付

Worker route 是本文件：从 `docs/README.md` 唯一链读取完整 `USER_REQUIREMENTS`/`DELIVERY`，再读本合同与其点名的 PRODUCT 高级配置/中心应用/两层限制、ARCHITECTURE 总体框架/依赖方向、适用 catalog N06-F07/N04-F07/N06-F06/F05、直接实现和 Reference；只按动作读 `GITHUB` 与 `CODEX_ROLE_WORKFLOW`。本人消息箱 `WORKER-PM10-1530`，直接上级 `PM10-1530`，统一工具 `/work/xui/tools/role-mailbox/role-mailbox`、唯一库 `/work/xui/.local/role-mailbox/state.sqlite3`。Worker 从冻结树实核 assigned cwd、detached HEAD、STATUS blob、自有 capi 环境、独立持久 thread/非空 turn、`gpt-6-sol/high`、danger-full-access/never及 App Server 列表可见，首次 fresh 后 report status。收到临时指令明确 ack；文档版本按 `GITHUB` 的取得/集成回执；交付用 delivered，不启动父任务。

Worker 在 detached 树提交 allowlist 内产品与本 task 的实施证据，向 PM 报 commit、实际路径、最小真实命令/结果、Reference 与剩余边界并自然 final。PM 在唯一 PR fixed head 独立验收后管理合并、Worker 归档与精确资源回收。无须展开历史任务会话或 archive。

## 实施与验收证据

待唯一 Worker 填写实际冻结 HEAD、原生 thread/turn、文档取得回执、产品提交、命令和结果；PM 独立固定 head 验收及合并收口随后补证。
