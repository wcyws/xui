# N08-F04 — ApplyPolicyDocument(policy)

任务：从 PM07 Bundle 的 opaque TrafficPolicy JSON 严格应用 PM10 typed policy 到 Node singleton current policy。

包含 Function ID：N08-F04 `ApplyPolicyDocument(policy)`。Function Issue
[#778](https://github.com/wcyws/xui/issues/778)；PM tracking
[#41](https://github.com/wcyws/xui/issues/41)；唯一实现 branch
`pm08/n08-f04-apply-policy-778`；只允许一个产品 PR。

## 合同与数据流

- Provider：PM07 `(*bundle.Bundle).TrafficPolicy() json.RawMessage`，只提供 opaque JSON。
- PM08：在 `internal/node/deploy/**` 严格 decode PM10-owned
  `trafficpolicy.TrafficPolicyDocument` 并显式调用 `Validate()`。
- Consumer/store：只调用 PM10 N03-F23 `ReplaceCurrentTrafficPolicy(ctx, policy)`；成功只替换
  `singleton_id=1` current policy，不清零、不修改 usage/counter。
- 输出：最小 `PolicyApplyResult`，只表达 policy apply 成功结果；不得借此实现完整 Apply pipeline。

Production policy 必须显式携带且只接受 `max_in_out`、`sum_in_out`、`outbound_only`。缺失/未知 mode、未知
JSON 字段、malformed JSON 或额外 JSON value 直接失败，无 fallback。decode/validate/store 任一失败立即停止；
decode/validate 失败时 store 零调用，store 阶段最多且恰好一次调用。

## Ownership 与允许路径

- 允许产品代码：`internal/node/deploy/**`。
- 允许文档：本文件；Worker 只对本任务 current/证据做实际去重、阶段更新、相关性归档建议和索引交接。
- 只读消费：`internal/contracts/trafficpolicy/**`、`internal/node/state/trafficpolicy/**`、
  `internal/contracts/bundle/**`；不得修改。
- PM08 README/tracking/领域 archive/index 由 PM08 收口，Worker 只提交精确建议，不越权修改。

## 最小验证

- 三种 mode 均严格 decode/validate 并传给 store。
- 缺失/未知 mode、未知字段、malformed/extra JSON 失败，store 零调用。
- store 成功只调用一次并返回成功结果；store error 原样保留为 cause 且立即返回。
- 使用 PM10 real repository + 临时已迁移 SQLite state.db 的最小集成证明：成功替换旧 policy，store failure
  保持旧 policy，且成功/失败均保持既有 usage/counter 不变。
- focused test、race、vet、gofmt、`git diff --check` 与 exact allowlist；全仓测试仅用于识别本改动 regression，
  不扩张无关矩阵。

## 明确不做

不调用 PM01 N03-F03；不实现 N02-F09、N08-F03/F05..F08、Slot、Controller policy、N05-F01、scheduler、
quota/enforcement、UI、商业计费、retry、fallback、新抽象层或共享合同修改。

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

- 2026-08-24：PM08 已完成并合并 docs-only intake checkpoint PR #777（merge `32247dc`）。
- Function Issue #778 已创建；唯一 branch `pm08/n08-f04-apply-policy-778` 基于
  `origin/main@32247dccf7f6efb3c18d12a69199a21f70d995ba`。
- Worker Session：待 Codex 正式新建任务 materialize；实现、验证、PR 与 handoff 尚未开始。
