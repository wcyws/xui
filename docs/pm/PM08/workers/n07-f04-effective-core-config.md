# N07-F04 有效 Xray 配置准备子片（#1607）

## 冻结任务

- Owner `PM08-1607`，直接上级 `SUPERVISOR`；唯一产品分支 `codex/pm08-n07-f04-effective-config-1607`，tracking [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一正式 Worker `WORKER-PM08-1607` 由 PM 创建、联系、验收和归档。
- 冻结基线：`6d2f3c45e49e654c2e022de16286455958640224`（#1606 已合并且本分支实际 fast-forward 取得）；Worker 工作树由 PM 在 `/work/xui/.worktrees/pm08-n07-f04-worker-1607` 建立干净 detached，实际提交和 thread/turn 回执启动后补记。
- 本片只交完整 N07-F04 中启动前的纯内容准备。完整 N07-F04/N08-F06 的文件检查、置入、Core 启停、运行/失败恢复、策略保存、F05 执行和真实结果仍由后继 PM08/PM10 按现有 owner 接续；不以候选 JSON 声称业务 ready。

## 输入、输出和配对

在 `internal/node/deploy/xrayconfig` 新包导出：

```go
func PrepareEffectiveConfig(original []byte, plan quota.EnforcementPlan) ([]byte, error)
```

`original` 是 caller 从本次 Bundle/已保留来源取得、未经过用户过滤的完整 Xray CoreConfig；`plan` 是**同次**完整七字段匹配策略、真实 Node A 周期计数、显式时间经已交 `quota.EvaluateAllPolicies` 得到的完整 Plan。未来 caller 负责 revision/Core/策略来源配对；本纯函数只验证 JSON 与 Plan 中可观察的 tag、protocol、原样统计身份和成员集合，不能从 JSON/Plan 独自证明 revision。Plan 不含 UUID/Flow/auth，不能用它造认证或读取旧 singleton 代替本次策略，也不能为生成 Plan 提前保存候选策略。

- 将完整 JSON 的每个 P0 `protocol="vless"` 或 `"hysteria"` 业务入站与一个 Plan 入站以最终 `tag`、`protocol` 精确一一对应；Plan 不能有多余入站，配置不能有未配对的 P0 业务入站。入站 ID/tag、同入站成员 `ClientID`/`XrayUserStatIdentity` 与原 `settings.clients[*].email` 必须非空且唯一，原成员集合与 Plan 成员集合完全相同；错配、重复或缺失返回 `nil,error`，不产生部分配置。
- 根据 `plan.Node.Allowed`、对应入站 `Decision.Allowed` 与成员 `Decision.Allowed` 同时决定每个客户端是否保留；父拒绝与子允许等矛盾计划返回 `nil,error`。Node A 耗尽时所有 P0 入站的允许集为空。保持各入站原客户端顺序，允许者保留**整个原对象**，包括 VLESS `id/flow/email`、Hysteria `auth/email/level` 与其他原有字段；拒绝者从该入站 `settings.clients` 移除。
- 即使没有允许用户，也把每个 P0 入站的 `settings.clients` 明确编码为 `[]`。原 `settings.users` 如存在仍保持，但官方 Xray 在 `clients` 非 nil 时优先取 `clients`，避免 Hysteria 回落。API/控制入站和非 P0 配置、路由、出站、策略等语义保持；`original` 字节不变。输出是新的候选 JSON 字节，不写任何文件或持久状态。
- 非法 JSON、根不是对象、`inbounds`/P0 `settings.clients` 不是数组、缺 tag 或客户端 email 等可观察配对错误均返回 `nil,error`。不复制官方完整 schema 校验；后续由已有 Xray `TestConfig` 检查产物。错误可指出所在 tag/字段，不记录原始认证材料。

此 P0 专用小包只处理 Xray JSON，Bundle 的 CoreType/CoreConfig 共享边界继续保持中立。现有 `internal/node/quota` 的同包测试导入 `internal/node/deploy`，因此把 `quota.EnforcementPlan` 引入 `deploy` 根包会形成实际 Go 测试导入环；专用子包避免改现有测试、quota 或共享接口。不得为本片新增第二配置真相、通用 Core capability 或包装服务。

## 直接依赖与证明

- 上游：PM07 Bundle/PM08 `ReadCurrentBundle` 的完整未过滤 CoreConfig；PM10 F01 `EnforcementPlan{NodeID,Node,Inbounds{InboundID,XrayTag,Protocol,Decision,Members{ClientID,XrayUserStatIdentity,Decision}}}`。实际 F05 `matchApplyTargets` 对原始 JSON 按 P0 tag/身份配对；实际 F08 只过滤 Hysteria，F09 替换整份文件会重新带入原始 VLESS。该顺序问题属于后续 PM10 消费调整，不在本片改 F05/F08。
- 最小证明：真实 `BuildTrafficPolicy` 或 `BuildMatchedPolicyBundle` 得到同次完整七字段策略；只读地交给真实 F01，Node A 用生产 `CounterRepo` 的准确持久 `CycleUsage` 和显式时间，不能手写 Plan/fake 决定或先把候选策略写入旧 singleton。再用本函数与固定官方 Xray `v26.7.28@5ca6f4b7` 的配置检查证明混合 VLESS/Hysteria 允许与拒绝、Node A 耗尽、显式空 `[]`、允许认证和其他配置、原始输入保持；一个真实 tag/protocol/身份错配须返回零产物。测试中仅为 F01 的策略 reader 接口投递刚由生产 builder 得到的策略值，不伪造其决策，实际 A 计数仍从生产 Node repo 读取。必要证据满足即收口，不扩展到 Core 运行或全量错误矩阵。
- 精确 Worker 写入白名单：`internal/node/deploy/xrayconfig/effective_core_config.go`、`internal/node/deploy/xrayconfig/effective_core_config_test.go`、**本任务文件**。`docs/pm/PM08/README.md` 仅 PM 写。既有 deploy leaf、quota、Xray runtime、schema/migrations、shared contracts、Agent/IPC、catalog 全部只读；无获准业务代码删除。
- 以产品提交、指定测试命令/结果、`gofmt`、`git diff --check`、Reference 采用/拒绝及原样保留边界给 PM 交付。PM 在固定产品 head 独立读 diff 和运行定向真实证明，负责唯一 PR/合并/Issue/tracking/下游与 Worker 自然生命周期。

## Reference 与工作链

- PM 已实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go`、`infra/conf/hysteria.go`（两协议 `clients` 非 nil 优先于 `users`）、`proxy/vless/validator.go`（缺用户删除报 not found）、`app/proxyman/command/command.go`（当前运行用户可读）；采用原对象过滤/空数组，拒绝吞缺用户错误或用 Plan 合成认证。
- PM 已实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-285,1355-1485`；采用从原始输入算允许集合，不采用它的商业 DB 状态、热应用失败重启兜底和忽略缺 handler。Worker 也需实际读上述适用源码并在交付补记观察/选择，不能只转述本文件。
- 启动从 `docs/README.md` 唯一链、Worker 以本文件为 route；适用 PRODUCT 的中心保存/单配置/两层限制/Core 扩展，ARCHITECTURE 的总体框架/Node 领域/单路径/依赖方向，完整 N07-F04、直接 F01/N08-F06/N04-F02 合同。必要历史只读 `docs/archive/2026-09-28_APPLY_INPUT_ALIGNMENT.md` 与 [#1604 结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)。普通技术先 Reference 自主选择；发现合同与上位要求冲突，Worker→PM08→SUPERVISOR 沿链纠正。Worker 不读/管理 Zcode。
- 正式通信按 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑`：共享 `/work/xui/.local/role-mailbox/state.sqlite3`，本人 `WORKER-PM08-1607`、直属 `PM08-1607`、上级 `SUPERVISOR`；报告进入 PM 消息箱，不启动父 turn。发布后按 `docs/core/GITHUB.md#相关文档的及时同步` 实际 fetch/read/集成并回执路径、commit/blob；完成由 PM 验收，`delivered`/turn completed/PM accepted 各是不同事实。

## Worker 实施与验证

- `WORKER-PM08-1607` 从干净 detached `b5668b329e8363275c47c79d36f54ba1471d24b3` 核启动；实际 `gpt-6-sol/high`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/auth。冻结 task/PM08 README/global STATUS blobs 分别为 `60700189aaf27016f9c3c043425b54c4d0eff165`、`189a91fe728fa87eedfbeece7dce688045a593e8`、`d19fbe8aa03dada567c66b7dc4577bca9678070c`。收到 PM08 的 README-only 启动记录后，fetch/read `c5d4354d30f848ccd95b8bd72dba1ea3c39ce680` 并在干净 detached 树 fast-forward；集成 HEAD 为该提交、README blob `126dc040f5487918a1f07435472a4ab702926473`，task blob 未变，已通过消息箱 `pm08-1607-readme-startup-c5d4354d` handled 回执。
- 新增 `internal/node/deploy/xrayconfig` 纯准备函数：完整 JSON 的 P0 入站按 tag/protocol 与完整 Plan 一一配对，同入站按原样 email 与稳定 ClientID 配对，拒绝缺失/重复/父子允许矛盾并返回 nil/error；允许者原对象按源顺序保留，拒绝者删除，所有 P0 `clients` 含全拒绝时均写显式 `[]`。原始 `[]byte` 不改，非 P0 内容、Hysteria `users` 与未请求配置语义保留。函数不推断 revision、不合成认证、不读旧 singleton，也不写配置/策略/运行状态。
- 定向证明在测试中用生产 Controller policy/ledger repository 和 `BuildTrafficPolicy` 从同一 `CompiledNode{JSON, final identities, bindings}` 生成完整七字段值；仅用窄 `CurrentTrafficPolicy` 测试 reader 把该值交给真实 `EvaluateAllPolicies`，Node A 经生产 Node DB/`CounterRepo.AddDelta` 的持久 `CycleUsage` 读取，传显式时间。生产 counter 的历史累计/raw 与周期值不同；B 允许/拒绝由生产资格服务生成。混合 VLESS/Hysteria 各有允许/拒绝，A 恰达阈值后两入站 `clients` 都是 `[]`，允许 UUID/Flow、auth/email/level 和所有未请求 JSON 对象按值保持，原始输入按字节保持；已配对第一入站后第二入站真实 tag 错配返回 nil/error。两份候选均写入测试临时路径，经固定官方 `Xray 26.7.28@5ca6f4b7` 的生产 `xray.TestConfig` 成功检查。
- Worker 实读固定 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go`、`infra/conf/hysteria.go`：两者在 `Clients != nil` 时取代 `Users`；采用原对象过滤及全拒绝显式空数组。`proxy/vless/validator.go` 的缺用户删除返回 not found，`app/proxyman/command/command.go` 的移除与读取绑定当前 handler；不采用吞缺用户错误、从 Plan 造 UUID/auth 或把本候选当已运行用户。实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-285,1355-1485`：采用基于原始输入和允许集合准备客户端；不采用其商业 DB 状态、热应用失败重启兜底、忽略缺 handler 或构造新认证对象。
- 指定命令：`/home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy/xrayconfig -run '^TestPrepareEffectiveConfig' -count=1 -v -timeout=180s`，`1 PASS/0 FAIL/0 SKIP`；两份新 Go 文件 `gofmt`，提交前暂存 diff-check。这里只证明有效候选内容和官方配置可接受；没有生产 caller、有效文件置入、Core 启停、F05/F08/完整 Apply 或执行回报，由 PM08/PM10 后继按已冻 owner 接续。

## PM 固定产品验收与交接

- Worker 产品提交 `f3022a16c7b4a57b5ba6528ce181cf5bbfe67aaf` 在唯一 [PR #1608](https://github.com/wcyws/xui/pull/1608) 承载，delivery 288；原 turn 自然 completed/error=null。PM 独立读实现与测试，在该提交重复上述定向 `go test` 得 1 PASS/0 FAIL/SKIP、`go test ./internal/node/quota -run '^$' -count=1 -timeout=180s` 编译通过，`gofmt -l` 与 `git diff --check` 无输出，已登记 Worker accepted。验收只覆盖本纯准备子片。
- 后继 N07-F04/N08-F06 caller 必须从同次未过滤完整来源与真实七字段/实际 A 计数求得的 F01 Plan 调用本 API，再由既有 Xray `TestConfig` 和单配置 Apply 路径处理候选；F05 已可调用但需按有效配置集合与当前 Core/maps 调整生产消费，F08 混合重启仍需改为不会重新带入拒绝 VLESS。这个后继不由本片实现，也不把纯候选当 running/ready。
