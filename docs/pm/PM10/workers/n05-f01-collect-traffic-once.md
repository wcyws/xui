# N05-F01 — 单次真实流量采集

PM10 N05-F01 actual intake: Session 01a0be41-f2bf-7730-8bbe-36dfaa393836, assigned /home/capi/.codex/worktrees/af97/xui; rollout confirms gpt-6-astra/medium, danger-full-access/never, capi HOME=/home/capi and CODEX_HOME=/home/capi/.codex, gh wcyws and sudo -n verified. Fetch HEAD/origin/main=eecdcff5d29d58a652f8fe874dcbd25a8e4cea6a, clean detached. Only Supervisor and this PM currently active; no previous Role restored.

Frozen slice: N05-F01 synchronous CollectTrafficOnce; complete persisted collection policy first, actual Core boot before/after exactly one concrete QueryStats(ctx,"",false), stable maps, all baseline reads before writes, canonical scopes/node last. Only true NotFound is first zero baseline. Client/inbound/outbound directional sum cycle; node uses three existing modes. Preserve real cause and committed-only five-field report, partial commits on write failure, no rollback/retry. Caller supplies stable nodeID from MetaRepository.GetMeta(NodeIDMetaKey="node.id"), serial invocation and matching actual Core/policy. Same-user multi-inbound stats count once.

Product allowlist: internal/node/traffic/collect_once.go, collect_once_test.go, optional collect_once_integration_test.go. Worker owns docs/pm/PM10/workers/n05-f01-collect-traffic-once.md. PM owns PM10 README and only N05-F01 input/state/accurate interface in FUNCTION_CONTRACTS.md and active_function_ownership.csv; Calls/ID/5 points/owner unchanged. No schema/migration/shared policy/other PM/Agent/Controller changes, no business deletion, no timer/ledger/eligibility/reset/enforcement/Push/Apply.

Acceptance requires pinned official Core real VLESS traffic through same user on two inbounds from same compiler JSON/maps, concrete Stats, production MigrateStateDB real SQLite/reopen; no seeded counters or skipped main proof. Minimal failures/reset/restart/partial-write retry checks only. Reference and contract source: https://github.com/wcyws/xui/issues/1342#issuecomment-5749020624 . Correction: B #1345 now MERGED at 427a893d2a173b1a0d7b85c602446a920381e6eb; A #1341 and migrations 2010/2011 already delivered, not repeated. PM independently accepts and merges then archives naturally completed Worker and reclaims only owned clean resources. No allowed workaround/debt.

Zcode: none (mandatory cumulative source/state consistency; #287 no new accepted Reference ID; #288/#289/#292 UI/asset/export triggers unaffected, fresh read confirms Reserve). Existing c002/lock/six preservation refs/old stack and /tmp/xui-pm17-f21-preservation untouched.


## Worker route / owned current

从实际 assigned cwd 的 docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive/README 索引 → 本任务文件（Worker route/current）→ fresh Role/Git/GitHub/catalog/代码；读 DELIVERY/GITHUB 相关规则。仅展开 PM10 README 直达 counter Get、独立 cycleDelta、full collection policy、node usage 与固定评论，官方 Core 真实流量参考 remove_vless_user_integration_test.go。不读取管理等待 Zcode。

Worker 只改三个允许产品文件和本任务文件；PM 独占 README/catalog。阶段性整理本任务接口/状态/证据，直接替换失效描述，保留有用合同/固定证据；跨 ownership 索引或历史迁移需交 PM，不另改文档。普通实现缺口先读实际 Reference/provider 自主最小实现；关键产品/路径冲突给 PM 精确证据。

唯一产品分支 codex/pm10-n05-f01-collect-1347，Issue #1347，tracking #715，协调 #1346；仅一个 PR。Worker 在 assigned cwd fetch 后 detach 到 PM 冻结提交开发，提交后返回 exact head，PM 在唯一分支集成。不得另建 worktree/第二分支。

## 实现与验收记录

Worker 尚待启动；PM 后续核验 actual turn_context。最终需精确接口、Reference exact commit/文件/采用拒绝理由、真实 Core 版本与测试命令结果、error/report/SQLite证明。
