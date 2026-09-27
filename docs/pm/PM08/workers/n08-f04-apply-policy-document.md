# N08-F04 — ApplyPolicyDocument 与完整策略验证

PM10 [#1494 已验收 task](../../PM10/workers/c23-f09-matched-policy.md) 将现有四字段 collection codec 扩为七字段完整匹配策略（新增 A bytes、每 Client 资格/原因/可空到期、每 inbound 协议/成员）。PM08 生产 `ApplyPolicyDocument` 仍用现有 strict decode→`Validate()`→PM10 singleton store；严格四字段显式 Apply/store 与采集读取保留，七字段也可同次保存。新 `CurrentTrafficPolicy` 完整读侧才用 `ValidateFull()` 拒绝旧 v5 四字段，不填默认资格或 A=0。#1494 的直接 fixture/消费证明仅授权修改 `apply_policy_test.go`，由 PM10 唯一集成；本文件下述 #778/#824 固定四字段版本证据不重写，不把存储 Applied=true 当限制执行。#1494 在唯一 [PR #1497](https://github.com/wcyws/xui/pull/1497) 固定 head `ff8354cc` 已由 PM10 独立验收，PM08 生产函数未改。

PM08 已交付 [Issue #778](https://github.com/wcyws/xui/issues/778) /
[PR #824](https://github.com/wcyws/xui/pull/824) 的 full typed policy 修正。
原实现分支 `pm08/n08-f04-full-policy-correction-778` 已回收。当前文档任务见 [PM README](../README.md)。

精确接口为 `ApplyPolicyDocument(ctx context.Context, policy json.RawMessage, store TrafficPolicyStore) (PolicyApplyResult, error)`，
实现 `internal/node/deploy/apply_policy.go`；原 correction 仅修改 `apply_policy_test.go`，没有产品行为变更。

## 合同与数据流

- Provider：PM07 `(*bundle.Bundle).TrafficPolicy() json.RawMessage`，只提供 opaque JSON。
- PM08：在 `internal/node/deploy/**` 严格 decode PM10-owned
  `trafficpolicy.TrafficPolicyDocument` 并显式调用 `Validate()`。
- Consumer/store：只调用 PM10 N03-F23 `ReplaceCurrentTrafficPolicy(ctx, policy)`；成功只替换
  `singleton_id=1` current policy，不清零、不修改 usage/counter。
- 输出：既有最小 `PolicyApplyResult`，只表达 policy apply 成功结果；不得借此实现完整 Apply pipeline。

Production policy 必须显式携带且只接受 `max_in_out`、`sum_in_out`、`outbound_only`，并显式携带
`client_identities`、`inbound_identities`、`outbound_identities`。三类 map 原样传给 store。missing/unknown/
duplicate/conflict/corrupt/trailing/invalid 输入直接失败，无 fallback。decode/validate/store 任一失败立即停止；
decode/validate 失败时 store 零调用，store 阶段恰好一次调用。

当前 Apply 路径规划为 N02-F09 → N08-F06 → N08-F04；N08-F06 尚未实现，不能把 Bundle getter
和本 leaf 的组合测试视为 production Apply caller。catalog 另保留 N02-F03 registry 关系，也不表示实际接线。
本 leaf 严格解码/存储成功只代表 collection policy 落库；运行确认、资格/限制执行和完整 Apply 仍由上层闭合。

## 固定版本验证范围

- 三种 mode 与三类 identity maps 均严格 decode/validate 并完整原样传给 store。
- missing/unknown/duplicate/conflict/corrupt/trailing/invalid JSON 失败，store 零调用。
- store 成功只调用一次并返回成功结果；store error 原样保留为 cause 且立即返回。
- 使用 PM10 real repository + 临时已迁移 SQLite state.db 的最小集成证明：成功完整替换旧 policy，store
  failure 保持旧完整 policy，且成功/失败均保持既有 usage/counter 不变。
- 原交付运行 focused test、race、vet、gofmt、diff/path checks，具体命令见下；本轮未重跑产品测试。

## 固定版本修复与验证（2026-08-29）

- 原 correction baseline：`origin/main@3f48f0ef3ecc9148d0cece6aea05b4594e10a5cc`；PM10 full-policy #821
  merge 已在 main。旧 #779 production seam 仍存在；baseline `go test -count=1 ./internal/node/deploy`
  在 `apply_policy_test.go` 的含 slice typed struct 直接比较处 build fail，且未证明完整文档。
- 已完成最小 correction 的本地实现：仅修改 `internal/node/deploy/apply_policy_test.go`，将 mode-only
  fixtures 改为完整四字段文档，验证三种 mode、三类 identity slices 的完整顺序和值；补齐
  missing/unknown/duplicate/conflict/corrupt/trailing/invalid 的 zero-store 失败断言；真实 SQLite
  repository 成功/失败分别验证完整 policy 替换/保留与 counters 不变；移除测试 helper 中已由
  `statecore.MigrateStateDB` 组合执行的重复 traffic migration。
- 原交付验证：baseline focused build failure 已复现；修正后
  `go test -count=100 -run '^TestApplyPolicyDocument' ./internal/node/deploy`、
  `go test -race -count=20 -run '^TestApplyPolicyDocument' ./internal/node/deploy`、
  `go vet ./internal/node/deploy`、
  `go test -count=1 ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./internal/node/deploy`、
  `gofmt -d`、`git diff --check` 与相对 Worker 起点 `77cea776026b637ada0c55614db2976bc0abb134` 的 exact
  allowlist 均通过。未运行全仓测试，未产生新的范围外失败；
  未发现需要修改共享 contract、PM10 store、其他 ownership 或删除业务/fallback/兼容逻辑的情况。
- 实现提交 `a7ff864d592ecad05ad4119ecaab119695c61f2a`；证据提交 `7beb157d5ce92647ce3a8f1946ce8e0045814658`，
  `3963800039a4bfd17cb007b4bff3755b25c65b6a` 校正 fixed-head/allowlist；最终验收与 merge 见下。
- 已证明 Bundle opaque JSON → strict decode/Validate → N03-F23 单次保存完整 policy。解码/校验失败零 store
  调用；store 失败保留 cause 与旧完整 policy，成功/失败均不改变 usage/counters。它不证明上层运行顺序已实现。

## 历史基线

原 mode-only delivery #778/#779、Worker recovery、accepted head 与 merge 的逐项证据只保留在 Git/GitHub；
不得把该旧验收恢复成 full typed correction 已完成。

## Final lifecycle closeout

- Worker implementation `a7ff864d592ecad05ad4119ecaab119695c61f2a`；Worker final reviewed head
  `1c830a26b377252137034412efb2a1127d9c088c`；PM accepted/final PR head
  `cc123e6c895b037fcd93b489ec629370f09b2885`；product merge
  `4b77fb4eeb4e9eef4aa52e30d2d06b95141d03fd`。
- Function Issue #778 CLOSED；唯一产品 PR #824 MERGED。PM 独立 fixed-head review 与 focused ×100、race ×20、
  PM10 contract/store/deploy、affected vet、`go build ./...`、gofmt/diff/path checks 全部 PASS。
- 正式 Worker Session `01a04923-f417-7862-8eba-f2c6c0a121bb` 已归档；clean assigned worktree、本地/远端产品 branch 已回收。无 blocker、workaround 或 functional debt。
- tracking #41 保持 OPEN；原 Worker 不恢复。N08-F06/N07-F04、N05-F01、资格/Agent/限制编排仍是产品缺口；其他 Function 的现状不能从本次旧叶子交付推断。
