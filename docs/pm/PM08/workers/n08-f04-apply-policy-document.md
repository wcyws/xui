# N08-F04 — full TrafficPolicyDocument apply correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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
  `N03-F03` 历史线索。Worker 不读取、恢复、管理或等待 Zcode，候选只报 PM。
- current 缺失、合同/ownership 冲突或实现需要越权修改时立即停止，按 Worker → PM08 → Supervisor 上报
  exact path、影响和待裁决项，不自行补造产品含义。
- 正式 Worker 必须只使用系统为其实际分配的 cwd/worktree；不得 cd 或切换共享 `/work/xui` 到产品 branch。
  共享 `/work/xui` 仅作 fresh read-only main 核验。保留当前 Linux 用户自己的 HOME、Codex HOME、配置、
  认证和 token，并核验完全访问/root 级权限能力。

## 当前状态

- fresh correction baseline：`origin/main@3f48f0ef3ecc9148d0cece6aea05b4594e10a5cc`；PM10 full-policy #821
  merge 已在 main。旧 #779 production seam 仍存在；baseline `go test -count=1 ./internal/node/deploy`
  在 `apply_policy_test.go` 的含 slice typed struct 直接比较处 build fail，且未证明完整文档。
- Worker startup 已 materialize：本 Session `01a04923-f417-7862-8eba-f2c6c0a121bb`，正式 Worker，
  `gpt-5.6-luna` / `max`；root saved project/host，当前 root 用户自己的 `HOME=/root`、
  `CODEX_HOME=/root/.codex`、配置与 GitHub auth；完全访问，filesystem unrestricted/danger-full-access，
  sandbox disabled，approval never。assigned cwd/worktree 为
  `/root/.codex/worktrees/dcae/xui`，未进入 PM 或其他 worktree。
- 启动时该 cwd 曾 detached 于 setup head `77cea776026b637ada0c55614db2976bc0abb134`，因为目标分支
  当时暂由 PM assigned worktree `/root/.codex/worktrees/6050/xui` checkout；PM 明确释放后，本 Session
  仅在 assigned cwd 执行 `git switch pm08/n08-f04-full-policy-correction-778`，现已 materialize/attach：
  branch 与 upstream 同名、HEAD/setup head 均为 `77cea776026b637ada0c55614db2976bc0abb134`，worktree
  clean 后开始修改。该 detached → attach 是同一 Worker 启动状态，不是第二 Worker 或新分支。
- Fresh Git/GitHub：`origin=https://github.com/wcyws/xui.git`，`origin/main` 仍为上述 baseline；Issue #778
  为 OPEN（用户要求的 REOPENED），tracking #41 为 OPEN，目标 branch 与 Issue/PM 记录一致，目标 branch
  尚无产品 PR。`gh auth status` 使用当前 root 环境的 wcyws auth；未读取、恢复或管理 Zcode。
- Fresh active catalog/call edges：N08-F04 仅消费 PM10 N03-F23，N02-F09 调用 N08-F04；N05-F01、C23-F09
  仍为 PM10-owned adjacent functions，均未纳入本修改。实际代码确认 production 链为 Bundle opaque
  `TrafficPolicy()` → PM10 strict `UnmarshalJSON` → 显式 `Validate()` → 单次
  `ReplaceCurrentTrafficPolicy`；PM10 repository 只写 current policy，不访问 usage/counters。
- 已完成最小 correction 的本地实现：仅修改 `internal/node/deploy/apply_policy_test.go`，将 mode-only
  fixtures 改为完整四字段文档，验证三种 mode、三类 identity slices 的完整顺序和值；补齐
  missing/unknown/duplicate/conflict/corrupt/trailing/invalid 的 zero-store 失败断言；真实 SQLite
  repository 成功/失败分别验证完整 policy 替换/保留与 counters 不变；移除测试 helper 中已由
  `statecore.MigrateStateDB` 组合执行的重复 traffic migration。
- 当前验证（2026-08-29 fresh）：baseline focused build failure 已复现；修正后
  `go test -count=100 -run '^TestApplyPolicyDocument' ./internal/node/deploy`、
  `go test -race -count=20 -run '^TestApplyPolicyDocument' ./internal/node/deploy`、
  `go vet ./internal/node/deploy`、
  `go test -count=1 ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./internal/node/deploy`、
  `gofmt -d`、`git diff --check` 与相对 Worker 起点 `77cea776026b637ada0c55614db2976bc0abb134` 的 exact
  allowlist 均通过。未运行全仓测试，未产生新的范围外失败；
  未发现需要修改共享 contract、PM10 store、其他 ownership 或删除业务/fallback/兼容逻辑的情况。
- Ready handoff（2026-08-29）：implementation commit 为
  `a7ff864d592ecad05ad4119ecaab119695c61f2a`；Ready evidence commit 为
  `7beb157d5ce92647ce3a8f1946ce8e0045814658`；其后的 current-finalization commit
  `3963800039a4bfd17cb007b4bff3755b25c65b6a` 修正了 fixed-head/allowlist 口径。最新 remote head 由
  PM 在验收时 fresh 核验；本文件不声称能精确写入包含自身修正的最终 commit。前一实现提交包含完整
  policy fixture/strict failure assertions 与真实 repository success/failure evidence，后续文档提交收口
  本 current startup/progress/verification/handoff record；Worker 不创建 PR、不合并。
- 数据流闭环：PM07 Bundle `TrafficPolicy()` opaque JSON 进入 PM08 `ApplyPolicyDocument`，由 PM10 typed
  `UnmarshalJSON`/`Validate` 严格解码，再通过唯一 N03-F23 `ReplaceCurrentTrafficPolicy` 一次写入完整
  singleton policy；成功保留三类 identity slices，失败 zero-store，store failure 保留 cause，旧完整
  policy 与 usage/counters 保持不变。PM08 可在固定 head 上复查后创建唯一产品 PR并完成 review/merge/Issue
  closeout；本 Worker 没有 blocker 或功能性 technical debt。
- 文档/归档边界：本文件是唯一 Worker current，已去重写入 startup、合同/依赖、实现进度、验证和下一步；
  未迁移历史内容，暂无需要 PM08 修改 archive/index/README/tracking 的归档建议。本 Worker 未修改 PM08
  README、tracking #41、领域 archive/index 或 global route/catalog；PM setup head 已在 Worker 启动前预先
  带入 PM08 README/archive 的整理变更，Worker delta allowlist 不包含它们。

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
- 正式 Worker Session `01a04923-f417-7862-8eba-f2c6c0a121bb` 已归档；clean assigned worktree
  `/root/.codex/worktrees/dcae/xui`、本地/远端产品 branch 已回收。无 blocker、workaround 或 functional debt。
- tracking #41 保持 OPEN。N02-F09/C23-F09/N05-F01 与其余明确范围外工作均未启动；PM08 当前无 Active Worker。
