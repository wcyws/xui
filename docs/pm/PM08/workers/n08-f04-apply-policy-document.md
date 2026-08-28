# N08-F04 — full TrafficPolicyDocument apply correction

任务：在 PM10 full typed contract 合入后，修正 PM08 旧 mode-only fixture/build failure，并证明从 PM07 Bundle
opaque TrafficPolicy JSON 到 Node singleton current policy 的完整文档应用。

包含 Function ID：N08-F04 `ApplyPolicyDocument(policy)`。Function Issue
[#778](https://github.com/wcyws/xui/issues/778)（本 correction 复用并重开）；PM tracking
[#41](https://github.com/wcyws/xui/issues/41)；唯一实现 branch
`pm08/n08-f04-full-policy-correction-778`；只允许一个产品 PR。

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

## Ownership 与允许路径

- 允许产品代码：`internal/node/deploy/**`。
- 允许文档：本文件；Worker 只对本任务 current/证据做实际去重、阶段更新、相关性归档建议和索引交接。
- 只读消费：`internal/contracts/trafficpolicy/**`、`internal/node/state/trafficpolicy/**`、
  `internal/contracts/bundle/**`；不得修改。
- PM08 README/tracking/领域 archive/index 由 PM08 收口，Worker 只提交精确建议，不越权修改。

## 最小验证

- 三种 mode 与三类 identity maps 均严格 decode/validate 并完整原样传给 store。
- missing/unknown/duplicate/conflict/corrupt/trailing/invalid JSON 失败，store 零调用。
- store 成功只调用一次并返回成功结果；store error 原样保留为 cause 且立即返回。
- 使用 PM10 real repository + 临时已迁移 SQLite state.db 的最小集成证明：成功完整替换旧 policy，store
  failure 保持旧完整 policy，且成功/失败均保持既有 usage/counter 不变。
- focused test、race、vet、gofmt、`git diff --check` 与 exact allowlist；全仓测试仅用于识别本改动 regression，
  不扩张无关矩阵。

## 明确不做

不调用 PM01 N03-F03；不实现 N02-F09、C23-F09、N05-F01、PM01 state/core v5 assertions、PM09 metrics v5
assertion、PM04 identity、compiler/applied maps、N08-F03/F05..F08、Slot、scheduler、telemetry、quota/enforcement、
UI、商业计费、retry、fallback、新抽象层、共享合同修改、其他 Function 或全局 canonical。

## 启动与冲突规则

- 唯一启动链：`docs/README.md` → USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive 索引 → Worker task
  route（本文件）→ fresh Role/Git/GitHub/catalog/代码事实。按需再读 PM08 README、core/DELIVERY、core/GITHUB。
- 本任务需要精确展开：active N08-F04/N03-F23/N02-F09 catalog 与 call edges、PM10 typed contract/store、
  PM07 opaque `TrafficPolicy()`、现有 `internal/node/deploy/**`；旧 source 仅用于确认已被 active catalog 替代的
  `N03-F03` 历史线索。Zcode 未经用户当轮明确启用不得读取、恢复或管理。
- current 缺失、合同/ownership 冲突或实现需要越权修改时立即停止，按 Worker → PM08 → Supervisor 上报
  exact path、影响和待裁决项，不自行补造产品含义。
- 正式 Worker 必须只使用系统为其实际分配的 cwd/worktree；不得 cd 或切换共享 `/work/xui` 到产品 branch。
  共享 `/work/xui` 仅作 fresh read-only main 核验。保留当前 Linux 用户自己的 HOME、Codex HOME、配置、
  认证和 token，并核验完全访问/root 级权限能力。

## 当前状态

- fresh correction baseline：`origin/main@3f48f0ef3ecc9148d0cece6aea05b4594e10a5cc`；PM10 full-policy #821
  merge 已在 main。旧 #779 production seam 仍存在，但 `apply_policy_test.go` 使用 mode-only JSON 和直接比较
  含 slice 的 typed struct，baseline `go test -count=1 ./internal/node/deploy` build fail，且未证明完整文档。
- PM08 已在启动 Worker 前整理 README、本 current 与领域 archive：旧 #779 只保留为历史基线，本 correction
  独立保存合同、依赖、允许范围、已知 baseline failure 和下一步；global route/catalog 无需修改。
- Active Worker：尚未创建。PM 下一步重开唯一 #778，提交当前整理并 push 唯一 branch，然后通过 root saved
  project 创建一个 `gpt-5.6-luna` / `max`、完全访问的正式 Worker Session。启动验收后在本文件和 PM README
  记录 exact Session ID、assigned cwd/worktree、权限与 baseline。
- Worker 只做最小 correction，预计主要修改 `internal/node/deploy/apply_policy_test.go`；若发现必须修改共享
  contract、PM10 store、其他 ownership 或删除业务/fallback/兼容逻辑，立即按 Worker → PM08 → Supervisor
  上报 exact path、原因和影响并停止相关修改。

## 历史基线

原 mode-only delivery #778/#779、Worker systemError recovery、accepted head 与 merge
`106b315aec1abda09ea28c20306b3b8f21bb692d` 的逐项证据保留在
[`../archive/README.md`](../archive/README.md) 与 GitHub；不得把该旧验收恢复成 full typed correction 已完成。
