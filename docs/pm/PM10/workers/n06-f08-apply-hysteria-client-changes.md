# N06-F08 ApplyHysteriaClientChanges — #1564

## 冻结范围

本任务交付 PM10 的 N06-F08 可调用 Hysteria 限制消费者，来源为
[#1564](https://github.com/wcyws/xui/issues/1564)，tracking
[#715](https://github.com/wcyws/xui/issues/715)，主线
[#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支为
`codex/pm10-n06-f08-hysteria-1564`，PM assigned cwd 为
`/home/capi/.codex/worktrees/hysteria-consumer/xui`。

本片从 caller 同次取得的完整 Xray JSON 和完整 `EnforcementPlan` 生成每个
Hysteria 入站的完整允许用户集合，消费已交 PM08 N04-F09
`RuntimeStatusProvider.ReplaceHysteriaUsers`，并把其真实文件替换/运行结果直接
返回。认证材料只能从完整配置中的原始 client 对象取得；Plan、traffic-policy
maps、展示字段和数组位置都不能补造 `auth`、`email` 或 `level`。完整允许集合可以
为空；配置中未作用的协议、入站和字段必须保持。

本片不实现 N06-F05/F09/F10、上层 Apply/Agent、资格同步、policy/账本/schema，
不修改 PM08 provider、旧四字段 collection 链或任何业务 fallback。F05 仍拥有
Core 重建后对完整当前计划（含 VLESS 等其他协议）重施加限制；所有重施加成功后
才可报告业务 ready。本片没有生产 F05 caller。

## 冻结接口与数据流

Worker 只需新增本包实现与测试，生产调用 seam 为窄接口：

```go
type HysteriaClientChanges struct {
	Plan           EnforcementPlan
	Core           xray.ConfiguredCore
	CompleteConfig []byte
}

type HysteriaUserReplacer interface {
	ReplaceHysteriaUsers(
		context.Context,
		xray.ConfiguredCore,
		[]byte,
	) (xray.ReplaceHysteriaUsersResult, error)
}

func ApplyHysteriaClientChanges(
	ctx context.Context,
	provider HysteriaUserReplacer,
	changes HysteriaClientChanges,
) (xray.ReplaceHysteriaUsersResult, error)
```

生产实现传入 `*xray.RuntimeStatusProvider`。函数必须先在内存中校验并变换
`CompleteConfig`，成功后只调用 `provider.ReplaceHysteriaUsers` 一次；provider
错误直接返回其结果并以 `%w` 保留真实 cause。输入/配置/Plan 错误返回零
`xray.ReplaceHysteriaUsersResult`，且不调用 provider。

最小变换规则：

1. 完整配置必须是 JSON object，且有可读取的 `inbounds` array。逐个读取其中
   `protocol == "hysteria"` 的入站；`tag` 必须能在 Plan 中精确匹配一个同协议
   `InboundPlan.XrayTag`。所有 Hysteria 入站都必须处理，其他协议不触碰。
2. Hysteria 入站的 `settings.clients` 必须是 client object 的 array（允许空
   array）。每个 client 必须有非空 string `email`，并且同一入站不能有重复 email；
   原始 client object（包含 `auth`、`email`、可选 `level` 及其他字段）作为唯一
   认证材料来源。
3. 对匹配的 `InboundPlan`，仅保留其 `Members` 中 `Decision.Allowed == true`
   的 `XrayUserStatIdentity` 对应的真实配置 client；被拒绝、未在 Plan 中或不在
   完整配置中的用户不得凭 Plan/maps 伪造。允许成员必须能按原样 email 找到唯一
   配置 client，否则返回错误。输出保留配置原 client 顺序；允许集合为空时写入
   空 `clients` array。
4. 不改变除上述 Hysteria `settings.clients` 外的任何配置值。所有 Hysteria
   入站完成后，将完整 JSON 一次交给 N04-F09；不重试、不回滚、不缓存、不创建
   第二配置真相或恢复系统。

函数不承担业务 ready 判断；`err == nil` 且 provider 返回的
`RuntimeStatus.PID > 0` 是 N04-F09 的 Core 重建事实，F05 仍须随后重施加完整计划。
若 provider 在替换后失败，返回的 `ConfigReplaced` 和原错误必须原样可消费。

## 错误与边界

- 缺失/非法 JSON、缺少或错误类型的 `inbounds`、Hysteria tag/Plan 不唯一、
  settings/clients/email 无法读取、重复 email、允许身份无法匹配真实配置 client
  都返回带字段/入站上下文的错误，结果为零，不执行 provider。
- 不把拒绝的 `Decision` 当作删除配置或停用入站；它只决定本次 Hysteria
  `clients` 集合。空集合仍提交给 N04-F09。
- 不输出完整配置、`auth` 或其他认证材料；不吞掉 provider/Core/context 错误。
- 保持 `EnforcementPlan` 输入与原始配置字节不变；不存在可变全局状态。

## 真实 Reference 与采用边界

PM 实读 `/work/xui/reference_projects/Xray-core` pinned commit
`5ca6f4b7d4dc20a881d4330e498892697627ec0c`：

- `infra/conf/hysteria.go`：`HysteriaServerConfig.Clients`（兼容 `Users`）最终
  构造 `protocol.User`，认证 `Auth`、统计身份 `Email`、权限 `Level` 都来自同一
  配置 client；采用“保留原 client 对象”的配置真相，不从 Plan 合成凭据。
- `proxy/hysteria/server.go`：运行时按整组用户 validator 管理认证；采用完整
  集合替换的语义，不把 F08 扩为热 RPC 或单用户增删。

同时实读 XUI `internal/xraymodel/compiler/inbounds.go`：最终 Hysteria 入站为
`protocol: "hysteria"`、`settings.version: 2`、`settings.clients`，client 的
`auth` 与 `email` 由同次 compiler 输出；采用 `XrayTag` 和
`XrayUserStatIdentity` 作为匹配键。实读现有
`internal/node/quota/evaluate_all_policies.go`、已交 VLESS consumer、
`internal/node/xray/replace_hysteria_users.go` 及
`docs/pm/PM08/workers/n04-f09-replace-hysteria-users.md`：沿用 Plan 的最终
决定、N04-F09 的一次调用/result/cause 边界，不重做 provider。

## Worker 精确 allowlist 与协作

唯一正式 Worker 标识为 `WORKER-PM10-1564`，由 PM 从本冻结提交分配独立的
`/work/xui/.worktrees/pm10-n06-f08-worker-1564` detached 工作树；若 native
worktree 能力不可用，只使用该精确 fallback 路径，不另造 PM 树。Worker 使用
现有 capi App Server、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、`danger-full-access/never`，首次核对
真实 thread、非空 turn、配置、cwd、HEAD、自有环境和列表可见性后报告 status。

Worker 只可新增/修改以下产品文件，并在本任务文件的实施段补充真实证据：

1. `internal/node/quota/apply_hysteria_client_changes.go`
2. `internal/node/quota/apply_hysteria_client_changes_test.go`
3. `internal/node/quota/apply_hysteria_client_changes_integration_test.go`
4. `docs/pm/PM10/workers/n06-f08-apply-hysteria-client-changes.md`

PM 独占 `docs/pm/PM10/README.md`、两份 catalog、Issue/tracking、唯一产品 PR、
独立验收、合并和 Worker 生命周期。Worker 不改现有 provider、其他产品路径、
全局文档、go.mod/go.sum 或调用边；需要范围外修改时先向 PM 报精确作用/边界。
不删除业务代码，不读/管理 Zcode，不启动 PM/Supervisor。

## 最小验证要求

Worker 定向证明：Plan→真实完整 config→F08→已交 N04-F09→官方 pinned Xray
核心行为；覆盖至少一个保留用户、一个被拒绝用户、空允许集合、多个 Hysteria
入站、未作用配置保持、Plan/config 错误不调用 provider、provider 只调用一次及
结果/cause 传播。集成验证可复用只读 binary
`/work/xui/.local/pm08-n04-f07-1524/xray`，但不把受控命令环境冒称生产
systemd；不重跑 N04-F09 完整 provider 矩阵，不扩 OS/systemd 错误穷举。

必要的 `gofmt`、`git diff --check` 和本包定向 Go 测试必须通过；PM 在 Worker
交付固定产品 head 上独立重跑同一最小链，确认未越 allowlist 后再合并唯一 PR。

## 实施与验收证据

（Worker 交付后由 PM 填写真实产品提交、task/README/catalog 版本、定向命令与
PASS/FAIL/SKIP、官方 Core 证据、PR/验收评论、下游交接及自然终态；本段不是预先
声明的完成证据。）

## Worker 实施证据

- 实际 Worker detached HEAD 基于冻结提交 `633de1b6ad555723c33c93791bab096cf898f822`，实现提交为 `2aa9d902246ac36f034e68c462b826a758b0a264`。
- 允许路径仅新增：`internal/node/quota/apply_hysteria_client_changes.go`、`internal/node/quota/apply_hysteria_client_changes_test.go`、`internal/node/quota/apply_hysteria_client_changes_integration_test.go`；本任务文件本次证据更新仍在 allowlist 内。未改 provider、go.mod/go.sum、其他产品路径或全局文档。
- `export PATH=/usr/local/go/bin:$PATH; go test ./internal/node/quota -count=1`：PASS（本包 pinned 集成测试在未设置 `XRAY_BINARY` 时按合同 SKIP）。
- `export PATH=/usr/local/go/bin:$PATH; go test ./internal/node/quota -run 'TestApplyHysteriaClientChanges' -count=1`：PASS；覆盖多 Hysteria 入站、允许/拒绝成员、空集合、未作用配置保持、输入错误零调用、provider 一次调用及结果/cause 传播。
- `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/quota -run 'TestApplyHysteriaClientChangesAgainstPinnedXray(Config)?$' -count=1`：PASS；`...Config` 做配置检查，`TestApplyHysteriaClientChangesAgainstPinnedXray` 通过受控 `systemctl` harness 实际调用 `xray.NewRuntimeStatusProvider().ReplaceHysteriaUsers`，驱动 pinned official Xray `26.7.28 / 5ca6f4b` 重启，并证明允许用户成功、被拒用户失败、未作用 Hysteria 入站保持、真实 `ConfigReplaced` 与正 PID。
- `export PATH=/usr/local/go/bin:$PATH; gofmt -w internal/node/quota/apply_hysteria_client_changes.go internal/node/quota/apply_hysteria_client_changes_test.go internal/node/quota/apply_hysteria_client_changes_integration_test.go`：PASS；`git diff --check`：PASS。
- 边界：F08 只在内存中按真实 Hysteria `tag` 与真实 client `email` 过滤原始 client 对象，允许集合可为空；非 Hysteria 配置保持；输入/Plan 错误不调用 provider；成功校验后 provider 恰调用一次并直接返回其 result/error。F05 的其他协议重施加与业务 ready 仍由上游负责。

## PM 独立验收

- 唯一 Worker `WORKER-PM10-1564` 从冻结提交 `633de1b6ad555723c33c93791bab096cf898f822` 在 detached `/work/xui/.worktrees/pm10-n06-f08-worker-1564` 启动；原生 thread `01a0e5fa-18e8-7a33-a237-f2c7705b81af`、初始非空 turn `01a0e5fa-1b9a-7823-b50e-31342ab11887`，实际 `gpt-6-sol/high`、`danger-full-access/never`、capi 自有环境和独立列表可见。初始 Worker 自然 `completed/error=null`，交付消息 #223 已由 PM 接受；Supervisor 发现真实链路缺口后，PM 沿同一 Worker thread 复用修复 turns `01a0e643-3142-73a2-808b-b2e73b5f45ae`、`01a0e651-b426-7233-9f80-d49f80c624f7`，两者均自然 `completed/error=null`，最终 Worker HEAD 为 `bef5c522794043139d155dca9eb709932a493da7`。
- Worker 提交为初始 `2aa9d902246ac36f034e68c462b826a758b0a264`、证据 `6c486be9`，真实 provider runtime 修复 `914d2afdb54afee1afe1cd47b5953e6bc74fe8d7`、证据 `8c9bba0546d2c7b10ebdaa24900f6202e8958f9e`，恢复修复 `9926fcab984813cc798a25475686a3a4e2d9af98`、证据 `bef5c522794043139d155dca9eb709932a493da7`。PM 在 `07eb64dd536155d0b44175d6776ca511e4b4542d` 固定 head 完成独立验收，随后 follow-up [#1570](https://github.com/wcyws/xui/pull/1570) 合并为 `e8424eec3920b78295a0af3ce1b1d3dd7adc1486`；这些提交仅含获准 integration-test/task 文件，未改 provider、go.mod/go.sum、其他产品路径或 catalog，原产品实现 PR 为 [#1569](https://github.com/wcyws/xui/pull/1569)。
- PM 在该固定产品 head 独立运行：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/quota -run '^TestApplyHysteriaClientChangesAgainstPinnedXray(Config)?$' -count=1 -timeout=180s -v`（配置检查与真实 runtime 均 PASS），`go test ./internal/node/quota -run '^TestApplyHysteriaClientChanges' -count=1 -timeout=120s`（PASS），以及 `go test ./internal/node/quota -count=1 -timeout=180s`（PASS）。`gofmt -l` 无输出，`git diff --check` 通过；真实 pinned Xray 为 `26.7.28 / 5ca6f4b`。
- runtime 测试实际调用 `xray.NewRuntimeStatusProvider().ReplaceHysteriaUsers`，通过受控 `systemctl restart/show` harness 驱动官方 pinned Core。第一次完整配置过滤后，drop 用户真实访问失败，keep/control 成功，结果 `ConfigReplaced=true` 且 PID 为正；随后复用同一 `CompleteConfig` 仅将 drop 的 `Decision.Allowed` 改回 true，再次真实调用 provider，受控 systemctl 总计四次（两次 restart、两次 show），drop 恢复访问，keep/control 仍成功。配置-only 测试仅证明 `TestConfig` 接受生成 JSON；runtime 测试证明用户限制/恢复与 provider 真实结果，受控 harness 不宣称生产 systemd 部署。
- 独立代码/数据流核对确认：完整 JSON/Plan 错误返回零结果且 provider 零调用；按真实 Hysteria tag 与配置原始 client email 保留 allowed 原对象/顺序，允许集合可为空；非 Hysteria 配置保持；每次成功路径只调用一次 N04-F09 seam 并直接返回其 result/error cause。F05 的其他协议重施加与业务 ready 仍是后继。

### 原 Worker 修复 turn

- Supervisor 发现旧 pinned 测试仅使用 `pinnedHysteriaConfigProvider` 做 `TestConfig`，未覆盖 N04-F09 真实 provider；本轮只修改获准的 integration-test 与本任务文件。
- 修复提交：`914d2afdb54afee1afe1cd47b5953e6bc74fe8d7`。真实 runtime 测试使用临时 Xray server/client、TLS pin、两个 Hysteria 入站和受控 `systemctl restart/show`，不修改 provider 或生产代码。
- 本轮验证：上述 pinned runtime 定向测试 PASS；`go test ./internal/node/quota -run 'TestApplyHysteriaClientChanges' -count=1` PASS；`go test ./internal/node/quota -count=1` PASS；`gofmt` 与 `git diff --check` PASS。最终 HEAD 为 `914d2afdb54afee1afe1cd47b5953e6bc74fe8d7`（随后证据文档提交另行记录）。

### 第二个必要修复 turn

- 修复提交：`9926fcab984813cc798a25475686a3a4e2d9af98`。在同一 `TestApplyHysteriaClientChangesAgainstPinnedXray` 中复用同一完整 `CompleteConfig`，第一次过滤后确认 drop 失败、keep/control 成功；随后仅将 drop 的 `Decision.Allowed` 改为 `true`，再次通过真实 `xray.NewRuntimeStatusProvider().ReplaceHysteriaUsers` 应用。
- 第二次结果断言 `ConfigReplaced=true`、`RuntimeStatus.PID>0`，受控 systemctl 总调用为 4（两次 restart、两次 show）；官方 pinned Xray 再次证明 drop 恢复，keep/control 仍成功。
- 本 turn 命令结果：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/node/quota -run '^TestApplyHysteriaClientChangesAgainstPinnedXray$' -count=1 -v` PASS；`go test ./internal/node/quota -run '^TestApplyHysteriaClientChanges' -count=1` PASS；`go test ./internal/node/quota -count=1` PASS；`gofmt` PASS；`git diff --check` PASS。无 FAIL；未设置 `XRAY_BINARY` 的其他环境门控测试不属于本次真实 runtime 命令。
- 最终工作树 HEAD 为 `9926fcab984813cc798a25475686a3a4e2d9af98`；本证据文档提交后会产生新的最终 HEAD。范围仍仅为本 integration-test 与本任务证据文件，未改业务实现/provider/README/catalog/全局文档。
