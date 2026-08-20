# 01 — Three-Role Concurrent Delivery Specification

> **历史规划证据，不是 current canonical。** 本文件保留原始规划与细节追溯，不定义 current Role、PM
> ownership、启动、Git、合并或并发规范。当前权威入口与覆盖关系只认
> [`docs/source/README.md`](../README.md)、[`docs/user/USER_REQUIREMENTS.md`](../../user/USER_REQUIREMENTS.md)
> 和 [`docs/core/PRODUCT.md`](../../core/PRODUCT.md)。下方历史正文保持原样，仅作证据。

This workflow adapts the uploaded `three-role-delivery` skill to XPanel's explicit concurrent implementation model.

# 1. Role and persistence authority

## 1.1 User

The user owns:

- final product behavior and priorities;
- acceptance of architecture/Spec deviations;
- approval for release, DD or other materially irreversible external actions;
- risk appetite.

## 1.2 Global Agent / Supervisor

The Global Agent is the only user-facing control role.

It owns:

- canonical requirement baseline and Spec versions;
- whole-program module/function progress;
- PM lane creation, isolation and dependency order;
- cross-PM interface registry;
- program integration target;
- user updates and decision routing;
- closure and supersession of work packages.

It does **not** become a second writer to a PM integration target.

## 1.3 PM Agent / Integrator

Each PM owns one non-overlapping lane.

It owns:

- module boundaries and public interfaces;
- function contracts and direct call graph;
- data, file, database and event ownership;
- decomposition and quantitative Worker packages;
- the lane integration target as sole writer;
- candidate review, contract tests and accepted facts;
- all cross-module glue code within its lane;
- requests for cross-PM interface or Spec change.

The PM may implement integration/glue functions directly.

## 1.4 Worker Agent

A Worker owns only one bounded candidate line.

It:

- implements listed function IDs in an isolated checkout;
- implements leaf functions with no catalog-level direct function connection; any required connection is returned to the PM;
- adds scoped tests and fixtures;
- returns candidate identity, evidence and state;
- does not merge;
- does not self-assign follow-up work;
- does not change module/function connections, shared interfaces, schemas, routes, error codes or ownership.

## 1.5 Task-local reviewer/helper

A PM may use a task-local reviewer, researcher or test helper. It has no formal authority and cannot accept a candidate or alter contracts.

# 2. Canonical targets and single writers

| Target | Writer | Content |
|---|---|---|
| `docs/spec/*`, `coord/program.yaml`, program integration | Global Agent | Requirements, Spec, PM registry, cross-lane state |
| `integration/pmXX-*` | Corresponding PM only | Accepted Worker candidates and PM glue |
| `work/WP-*` isolated checkout | Assigned Worker only | Candidate implementation |
| Worker handoff artifact | Worker | Candidate identity and fresh evidence |
| PM lane report | PM | Accepted facts projected to Global Agent |

A role must never write to another role's active integration target.

# 3. Status model

## 3.1 Program/lane/package status

`Proposed → Ready → In Progress → Candidate → Review → Accepted → Integrated → Closed`

Exceptional states:

- `Waiting User`: a user-owned decision is required.
- `Waiting PM`: Worker found a contract gap.
- `Blocked`: a technical impasse has evidence.
- `Superseded`: a newer Spec/package replaces this item.
- `Cancelled`: explicitly stopped.

## 3.2 Function status

`Unplanned → Contracted → Assigned → Implemented → Verified → Accepted → Integrated`

Progress is computed from accepted function points, never from elapsed time.

# 4. Gates

## 4.1 Work-package gate — always

Before implementation, freeze:

- goal/value;
- included modules/functions;
- non-goals;
- function points;
- baseline commit;
- allowed/forbidden paths;
- direct caller/callee graph, with connected functions reserved for PM implementation;
- Definition of Done;
- approval boundaries;
- handback and stop conditions.

## 4.2 Deviation gate — on trigger

Required for:

- user-visible behavior change;
- new/removed module;
- function signature or call-graph change;
- database/shared DTO/API/error/event contract change;
- ownership or integration-target change;
- scope expansion.

Worker → PM for implementation gaps.
PM → Global Agent for cross-lane or Spec impact.
Global Agent → User for product/architecture impact.

## 4.3 Release/irreversible gate — on trigger

Explicit user approval is required before release/deployment to a live environment, DD/reinstall, destructive deletion or similar irreversible external action.

# 5. Quantification

Function points:

| Type | Points |
|---|---:|
| isolated CRUD/pure helper/UI leaf | 2 |
| normal stateful service/driver | 3 |
| complex compiler/collector/adapter | 4 |
| orchestrator/state machine | 5 |
| destructive/restore/slot switch/DD | 8 |

Default Worker package:

- one PM lane;
- one module;
- normally 2–6 function IDs; one function is allowed when it is the only isolated leaf that fits the module/path boundary;
- normally 6–14 points; smaller packages are allowed when combining them would create file or ownership overlap;
- non-overlapping allowed paths;
- one active Worker per PM lane by default;
- more than one Worker only when files and state ownership do not overlap.

# 6. Global Agent functions

| ID | Function | Input/intent | Output | Next/direct connection | Trigger |
|---|---|---|---|---|---|
| G-F01 | LoadAuthoritySet | 读取用户目标、最新 Spec、仓库指令、状态和测试入口 | AuthoritySet | G-F02,G-F08 | 任何工作开始前 |
| G-F02 | RebuildRequirementBaseline | 从用户消息提炼不可丢失约束并分配 RQ ID | RequirementBaseline | G-F03,G-F05 | 用户需求新增或旧基线缺失 |
| G-F03 | OpenSpecRevision | 创建新 Spec 版本并标记 supersedes | SpecRevision | G-F04,G-F07 | 存在行为或治理变化 |
| G-F04 | ClassifyUserChange | 将变化分类为 clarification/implementation/interface/product/release | ChangeClass | G-F05 | 收到用户新指令 |
| G-F05 | MapChangeImpact | 映射受影响 requirement/module/function/PM/WP | ImpactReport | G-F06,G-F07,G-F18 | ChangeClass 已确定 |
| G-F06 | FreezeAffectedLanes | 暂停受影响 PM 新 candidate 集成，不中断无关 lane | FreezeReport | G-F07,G-F18 | 接口或 Spec 变化影响在制工作 |
| G-F07 | UpdateCanonicalSpec | 更新需求基线、产品 Spec、函数目录和接口版本 | SpecDiff | G-F11,G-F13 | 用户批准的 Spec 变化 |
| G-F08 | CreateProgramIncrement | 定义本轮 outcome/scope/non-goals/appetite/DoD | ProgramIncrement | G-F09,G-F12 | 新一轮实现开始 |
| G-F09 | CreatePMLane | 为非重叠模块创建 lane、integration target 和单 writer | PMLane | G-F10,G-F13 | ProgramIncrement 已批准 |
| G-F10 | ValidateLaneIsolation | 检查模块/路径/接口 writer 无重叠 | IsolationReport | G-F13 | 创建或修改 lane |
| G-F11 | PublishIntegrationContracts | 登记跨 PM 接口版本和提供方/消费方 | ContractRegistry | G-F13,G-F18 | PM 完成接口设计 |
| G-F12 | OpenWorkPackageGate | 固定价值、范围、非目标、DoD 和审批边界 | GateRecord | G-F13 | 每个 PM lane 开始 |
| G-F13 | ApprovePMLanePlan | 接受 PM 的函数图、Worker 切片和依赖 DAG | LaneApproval | G-F14 | 契约和 isolation 合格 |
| G-F14 | TrackCanonicalProgress | 聚合 PM report、function points、candidate 和验证证据 | ProgramStatus | G-F15,G-F16,G-F23 | 周期观察或状态变化 |
| G-F15 | ReceivePMReport | 验证 PM 报告的 lane/base/candidate/accepted facts | AcceptedPMReport | G-F14,G-F17 | PM 提交进度或闭包 |
| G-F16 | DetectProgressDrift | 识别 scope 漂移、长期无状态变化或证据缺失 | DriftFinding | G-F17,G-F25,G-F26 | 进度聚合后 |
| G-F17 | DetectCrossLaneConflict | 识别路径、接口、schema、函数 ID、candidate 冲突 | ConflictReport | G-F18,G-F20 | PM 报告或 merge 前 |
| G-F18 | RouteInterfaceChange | 将跨 PM 接口变更送提供方 PM、消费方 PM 和必要的用户 Gate | InterfaceDecision | G-F06,G-F07,G-F11 | 跨 lane contract 变化 |
| G-F19 | RouteDeviationToUser | 把产品/架构/不可逆偏离用最小决策集提交用户 | UserDecisionRequest | G-F04,G-F05 | PM DeviationRequest 超出授权 |
| G-F20 | ResolvePriority | 在不改变用户目标时调整 lane 排序和依赖解锁 | PriorityPlan | G-F14 | 存在资源或依赖冲突 |
| G-F21 | MergeClosedPMLane | 将已关闭 lane candidate 合入 program integration target | MergeRecord | G-F22 | PM lane 完成且证据通过 |
| G-F22 | RunProgramVerification | 执行跨 lane 最小 E2E/contract checks | ProgramEvidence | G-F23,G-F28 | 一个或多个 lane 合入 |
| G-F23 | PublishUserUpdate | 向用户报告目标边界、所有权、已接受结果、漂移和下一决策 | UserUpdate | G-F14 | 有实质状态变化或需决策 |
| G-F24 | HandleWaitingUser | 冻结需要用户决定的边界并允许无关 lane 继续 | WaitingState | G-F23 | 缺少用户权威决定 |
| G-F25 | HandleBlockedLane | 记录有证据的技术阻塞、允许替代切片或停止 | BlockedState | G-F20,G-F23 | PM 证明技术阻塞 |
| G-F26 | ResetOrReplacePM | 冻结目标/base/candidate/open findings 后更换 PM | PMHandoff | G-F09,G-F13 | PM 失联、显式失败或用户停止 |
| G-F27 | RecordReleaseGate | 在 release/DD/不可逆外部动作前记录用户批准 | ReleaseGate | G-F28 | 触发不可逆动作 |
| G-F28 | CloseProgramIncrement | 确认 canonical facts、一致性、workspace、风险和无隐含下一包 | ClosureReport | G-F30 | DoD 或明确 blocker 完成 |
| G-F29 | GenerateStatusSnapshot | 生成机器可读 program_status.json/yaml | StatusArtifact | G-F14,G-F23 | 每次关键状态变化 |
| G-F30 | ArchiveSupersededSpec | 归档旧 Spec/manifest 并保留 superseded_by 链 | ArchiveRecord | 无 | 新 Spec 成为 canonical |

# 7. PM Agent functions

| ID | Function | Input/intent | Output | Next/direct connection | Trigger |
|---|---|---|---|---|---|
| P-F01 | AcceptLane | 接收 approved package、base、integration target、模块和审批边界 | LaneContext | P-F02,P-F03 | PM lane execution |
| P-F02 | ReadAuthority | 读取 Requirement Baseline、Spec、共享 contracts 和仓库指令 | AuthorityDigest | P-F04 | PM lane execution |
| P-F03 | InspectRepositoryState | 确认真实 host/worktree/git status/测试入口/无关改动 | RepoState | P-F04 | PM lane execution |
| P-F04 | BuildModuleMap | 建立本 lane 模块、路径、状态、生产者和消费者 | ModuleMap | P-F05,P-F08 | PM lane execution |
| P-F05 | DefineModulePublicInterface | 定义接口、DTO、schema、error/event、版本和 owner | ModuleContract | P-F06,P-F07 | PM lane execution |
| P-F06 | DefineFunctionContract | 为每个函数冻结签名、输入输出、前后置、状态和测试 | FunctionContract | P-F07,P-F11 | PM lane execution |
| P-F07 | DefineFunctionCallGraph | 明确 direct caller/callee、事务边界和失败传播 | CallGraph | P-F12,P-F13 | PM lane execution |
| P-F08 | DefineDataOwnership | 确定表/文件/state writer 和只读消费者 | OwnershipMap | P-F05,P-F12 | PM lane execution |
| P-F09 | DefineErrorAndDebugEvents | 为函数定义 error code、日志事件、trace 字段和 artifact | DebugContract | P-F13,P-F24 | PM lane execution |
| P-F10 | DefineFileOwnership | 将函数分配到路径/文件并防止 Worker 写重叠 | FileOwnership | P-F13 | PM lane execution |
| P-F11 | EstimateFunctionPoints | 按叶函数/适配器/状态机/破坏性操作量化 points | FunctionEstimate | P-F12 | PM lane execution |
| P-F12 | BuildDependencyDAG | 创建函数、Worker package、模块和 PM 依赖顺序 | LaneDAG | P-F13,P-F14 | PM lane execution |
| P-F13 | CreateWorkerDirective | 生成 baseline/函数/精确调用/路径/测试/停止条件 | WorkerDirective | P-F14 | PM lane execution |
| P-F14 | ActivateWorker | 创建隔离 checkout 并登记 active candidate line | WorkerAssignment | P-F15 | PM lane execution |
| P-F15 | ObserveWorker | 根据 commit/file/test/commentary 状态观察，不用 deadline | LivenessObservation | P-F16,P-F29 | PM lane execution |
| P-F16 | ReceiveCandidate | 接收 candidate identity、路径、证据、偏离和 clean state | CandidateHandoff | P-F17 | PM lane execution |
| P-F17 | VerifyCandidateIdentity | 验证 base/range/worktree/allowed paths/无额外 commit | CandidateIdentityCheck | P-F18 | PM lane execution |
| P-F18 | ReviewCodeAgainstContract | 逐函数对照冻结签名、调用图、状态和错误契约 | ReviewFindings | P-F19,P-F20,P-F21 | PM lane execution |
| P-F19 | RunScopedVerification | 运行能推翻行为的最小测试和 package gate | ScopedEvidence | P-F21 | PM lane execution |
| P-F20 | ReturnFindingToWorker | 同一 candidate line 返回具体 finding，不重开范围 | ReworkDirective | P-F15 | PM lane execution |
| P-F21 | AcceptCandidate | 记录 accepted range、evidence 和 unverified boundary | AcceptedCandidate | P-F22 | PM lane execution |
| P-F22 | IntegrateCandidate | 作为 lane integration target 单 writer 合入已接受 candidate | IntegrationRecord | P-F23,P-F24 | PM lane execution |
| P-F23 | ImplementGlueFunction | PM 直接实现跨模块/函数连接和小型授权修复 | GlueCandidate | P-F24 | PM lane execution |
| P-F24 | RunModuleContractTests | 验证模块内接口、事务、错误和 debug artifact | ModuleEvidence | P-F25,P-F26 | PM lane execution |
| P-F25 | RunCrossModuleTests | 验证本 lane 与冻结外部接口的 consumer/provider contract | CrossModuleEvidence | P-F26 | PM lane execution |
| P-F26 | UpdateLaneFacts | 更新函数状态、points、module status、candidate disposition | LaneStatus | P-F29 | PM lane execution |
| P-F27 | RequestCrossPMInterfaceChange | 提交提供方/消费方、旧新 contract、影响函数和迁移 | InterfaceChangeRequest | Supervisor G-F18 | PM lane execution |
| P-F28 | ReportDeviation | 报告超出 scope/架构/Spec/不可逆边界的偏离 | DeviationRequest | Supervisor G-F19 | PM lane execution |
| P-F29 | ReportProgress | 报告目标、writer、accepted evidence、drift、next gate | PMReport | Supervisor G-F15 | PM lane execution |
| P-F30 | CloseModule | 确认模块函数全接受、契约测试通过、canonical facts 更新 | ModuleClosure | P-F31 | PM lane execution |
| P-F31 | CloseLane | 确认无活跃未审 candidate、integration target 明确并交 Supervisor | LaneClosure | Supervisor G-F21 | PM lane execution |

# 8. Worker Agent functions

| ID | Function | Input/intent | Output | Next/direct connection | Trigger |
|---|---|---|---|---|---|
| W-F01 | AcceptDirective | 读取 baseline、目标函数、allowed/forbidden scope、测试和 handback | WorkerContext | W-F02 | Worker candidate execution |
| W-F02 | VerifyBaseline | 核对 base commit、worktree、路径和函数 contract | BaselineCheck | W-F03,W-F04 | Worker candidate execution |
| W-F03 | PrepareIsolatedCheckout | 创建或确认隔离 checkout，不触碰 PM integration target | WorkspaceState | W-F04 | Worker candidate execution |
| W-F04 | ReadFrozenContracts | 读取函数签名、精确 calls、DTO/error/schema；不重新设计 | ContractDigest | W-F05 | Worker candidate execution |
| W-F05 | ImplementAssignedFunction | 仅实现 directive 列出的函数和内部私有 helper | CodeChange | W-F06,W-F07 | Worker candidate execution |
| W-F06 | AddUnitTests | 按函数 contract 编写正常/边界/错误测试 | TestChange | W-F08 | Worker candidate execution |
| W-F07 | AddFixturesOrFakes | 只在 allowed paths 内增加必要 fixture/fake | FixtureChange | W-F08 | Worker candidate execution |
| W-F08 | RunScopedChecks | 运行 directive 指定测试/lint/build 并保存原始结果 | WorkerEvidence | W-F09,W-F10 | Worker candidate execution |
| W-F09 | RecordDeviation | 记录任何无法按 contract 实现的缺口，不自行改接口 | DeviationNote | W-F13 或 W-F10 | Worker candidate execution |
| W-F10 | CommitCandidate | 生成可识别 commit/range，保持范围单一 | CandidateIdentity | W-F11 | Worker candidate execution |
| W-F11 | BuildHandoff | 列出 candidate、paths、函数 IDs、证据、偏离、未验证边界和状态 | CandidateHandoff | W-F15 | Worker candidate execution |
| W-F12 | RespondToFindings | 在同一 candidate line 修复 PM finding 并重新验证 | UpdatedCandidate | W-F08 | Worker candidate execution |
| W-F13 | StopOnContractGap | 遇到接口/调用图/schema 不足时停止并请求 PM 决策 | WaitingPM | 无 | Worker candidate execution |
| W-F14 | CleanWorkspace | 确认无临时文件、无未声明改动、git status 可解释 | CleanState | W-F11 | Worker candidate execution |
| W-F15 | ReturnCandidate | 将 handoff 交回原 PM，不集成、不自派后续 | ReturnedCandidate | PM P-F16 | Worker candidate execution |

# 9. Handoff contracts

## 9.1 Global Agent → PM

```yaml
lane_id: PM02
program_increment: PI-001
spec_version: 2.0
baseline_commit: <sha>
integration_target: integration/pm02-xray-config
single_writer: PM02
modules: [C09, C10, C11, C12, C13, C14, C15, C16, C17]
scope:
  included: [...]
  non_goals: [...]
risk_appetite: functional_correctness_over_low_probability_hardening
definition_of_done: [...]
approval_boundaries:
  pm_may_decide: implementation_defaults
  supervisor_required: cross_pm_contract
  user_required: product_or_architecture_change
dependencies: [...]
```

## 9.2 PM → Worker

```yaml
work_package: WP-PM02-001
base_commit: <sha>
candidate_branch: work/WP-PM02-001
assigned_functions: [C11-F01, C11-F02]
allowed_paths:
  - internal/xraymodel/ir
forbidden_changes:
  - public function signatures
  - direct call graph
  - shared DTO/schema/error/event IDs
exact_calls:
  C11-F01: []  # Worker packages are catalog-level leaf functions
required_tests: [...]
handback:
  - candidate commit/range
  - changed paths
  - function IDs
  - fresh command results
  - deviations and unverified boundary
stop_conditions:
  - contract insufficient
  - change required outside allowed paths
  - unexpected baseline changes
```

## 9.3 Worker → PM

```yaml
work_package: WP-PM02-001
base_commit: <sha>
candidate_commits: [<sha>]
changed_paths: [...]
implemented_functions: [...]
verification:
  commands:
    - command: go test ./internal/xraymodel/ir/...
      result: pass
deviations: []
unverified_boundary: [...]
workspace_state:
  clean: true
  status: ""
```

## 9.4 PM → Global Agent

```yaml
lane_id: PM02
goal_boundary: ...
integration_target: integration/pm02-xray-config
accepted_candidates: [...]
accepted_function_points: 42
total_function_points: 244
module_state: ...
evidence: ...
drift: []
unverified_boundary: ...
next_gate: PM02-CONTRACT-TEST
release_status: not_requested
```

# 10. Spec-level change flow

1. Global Agent receives the user's change.
2. `G-F04 ClassifyUserChange`.
3. `G-F05 MapChangeImpact`.
4. Active affected Worker packages move to `Waiting PM` or `Superseded`; unrelated work continues.
5. Global Agent updates RQ IDs and Spec version.
6. Affected PMs update module/function contracts and Worker directives.
7. Cross-PM contract registry version increments.
8. No Worker resumes against the old contract.
9. Global Agent reports the exact accepted change and remaining effect to the user.

# 11. Progress observation

No role treats a polling interval as a deadline.

Credible progress includes:

- new candidate commits;
- changed files within allowed paths;
- fresh test output;
- PM review findings;
- function status movement;
- explicit contract questions;
- evidenced tool/build failures.

Repeated unchanged state plus no evidence may trigger PM observation, then reset only after explicit failure, user stop or confirmed loss.

# 12. Closure

A PM lane closes only when:

- all in-scope functions are `Accepted` or an explicit blocker is recorded;
- no unreviewed candidate is active;
- module and cross-module contract tests pass to the agreed level;
- canonical lane facts match integrated code;
- integration target and candidate disposition are unambiguous;
- remaining risk and unverified boundary are reported.

A program increment closes only after the Global Agent merges closed lanes, runs cross-lane verification, updates the canonical Spec/status and confirms no unapproved next package was inferred.
