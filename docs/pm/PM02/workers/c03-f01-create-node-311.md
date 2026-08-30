# C03-F01 — CreateNode(input) / Issue #311

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：实现 PM02 C03-F01 `CreateNode(input)`，保持唯一调用链
`C02-F09 HandleCreateNode -> C03-F01 CreateNode -> C01-F06 NodeRepo.Create`。

目标：校验最小节点创建输入，生成一次本地 opaque Node ID，调用 caller-owned
Node repository exactly once，并原样返回 repository 返回的 `Node`。

包含的 Function IDs：C03-F01。

输入/输出与调用接口：

- `CreateNodeInput{Alias, Host, Port, Credential}`，输出 `Node`。
- `NodeCreatorRepository.Create(context.Context, Node) (Node, error)` 是唯一
  persistence seam；输入映射为 `Alias/Host/SSHPort/CredentialID`。
- service 不拥有 DB、TxRunner、migration、HTTP 或远端连接生命周期。

主要代码路径：

- `internal/controller/nodes/create.go`
- `internal/controller/nodes/create_test.go`
- `internal/controller/nodes/create_integration_test.go`
- 本任务文件与 `docs/pm/PM02/README.md`

需要保持的错误/日志行为：

- nil context、空/首尾空白 alias/host/credential、port 非 `1..65535` 在
  ID/repository 前停止；public constructor 提供 repository 与 ID generator，不为
  nil receiver 或缺失私有 generator 注入状态增加运行时行为。
- valid path 只生成一次 opaque ID、只调用一次 repository；ID/repository
  failure 返回 zero `Node` 并保留 cause。
- 成功返回 repository 的 exact `Node`；`NODE_CREATED` 仅记录 opaque
  `node_id`/`credential_id` 等上下文，不记录 alias/host。
- 不做 DNS/IP reachability、SSH、deploy、Probe、Snapshot、retry 或 shared ID
  abstraction。

Reference 文件：无。以 Issue [#311](https://github.com/wcyws/xui/issues/311)、
PM tracking [#38](https://github.com/wcyws/xui/issues/38)、C01-F06/C01-F07
已合入的 repository contract 和现有 PM02 service 风格为准。

完成后如何证明行为：

- fake repository：success/exact entity、invalid/dependency/ID/repository
  stop points、call counts 与 causes；
- real `OpenControllerDB -> RunControllerMigrations -> credential repository
  create -> C03-F01 -> C01-F06 -> close/reopen -> C01-F07`；
- focused nodes/store/app tests、`gofmt`、`git diff --check`、allowed-path
  audit；不运行 broad/full、race、vet、coverage 或 security 矩阵。

修改链路、调用关系与数据流闭环：`CreateNodeInput -> validate -> one local
opaque ID -> one Node entity -> C01-F06 Create -> exact returned Node -> safe
NODE_CREATED log`。C01-F06 继续拥有 Node entity、timestamps、credential FK、
caller-owned DB/TxRunner 与 persistence；C01-F07 仅用于 close/reopen read proof。

GitHub PM issue / Worker issue：tracking [#38](https://github.com/wcyws/xui/issues/38)；
Worker [#311](https://github.com/wcyws/xui/issues/311)。

PM/Worker 启动与 recovery 证据：

- 原 Worker Session `019ffa5c-3693-7061-aacb-e4f83e8fe0b1` 在 terminal Standards
  阶段两次以相同 model-capacity `systemError` 终止；recovery PM 未联系、恢复或验收该
  Worker。
- 新正式 recovery Worker Session `019ffa7a-241f-7530-99cf-77ac1afc3f6e`，
  `gpt-5.6-luna` / reasoning `max`，启动时独立可见、可恢复、live `active` 且完全访问；
  `uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、danger-full-access /
  unrestricted filesystem、permission profile disabled、approval never。
- recovery worktree `/root/.codex/worktrees/1b5d/xui` 启动时 clean detached
  `HEAD=9777080ce32da3590efa206ed8f45f9f6106b854`；唯一分支
  `pm02/c03-f01-create-node-311` 的 local/remote/PR head 同值，fresh `origin/main` 为
  baseline `d546eda0d19b8821c4e4643a4d93fd67bd71d2da`；GitHub auth 为 `wcyws`。
- recovery Worker 只读 terminal review 结论：fixed product-equivalent head
  `9777080ce32da3590efa206ed8f45f9f6106b854` 的 Standards `0` concrete actionable
  findings、Spec `0`；未改文件、未新增 commit、未 push、未重复 product tests。PM 已接受并
  归档该 Worker，当前无 Active Worker。

PM fixed-head acceptance：完整 diff、调用关系与数据流闭环通过；exact five paths 为本任务
说明、PM02 README、`create.go`、`create_test.go`、`create_integration_test.go`。
PM fresh `TestNodeCreator` PASS（`0.010s`），store
`TestRepositoryCreate|TestRepositoryGet` PASS（`0.044s`），app migration reopen PASS
（`0.011s`），同范围组合命令 PASS（nodes `0.010s` / store `0.094s` / app `0.015s`）；
touched Go `gofmt -l` empty、baseline `git diff --check` PASS、allowed-path 与
local/remote/PR alignment PASS。唯一 PR [#312](https://github.com/wcyws/xui/pull/312)
现 Ready for Supervisor，保持 OPEN/unmerged；本次只追加 README/Worker note acceptance docs
sync，最终 delivery head 以 live PR metadata 为准。PM 不 merge、不关闭 Issue、不启动 C02-F09、
router/process、相邻 Function 或 Zcode。

## Supervisor P2 remediation

Supervisor 在 exact head `64ba638ac5abfd4e8398989d5484009febb4da2d` 的独立 gate
判定 Spec `0`、Standards `1` actionable P2：generic reflection typed-nil、nil receiver /
missing private generator behavior、generated-ID whitespace fallback 与 dependency error
string scanning/wrapping 均超出 Issue #311 的普通主链和 cause preservation 要求。

PM 创建的唯一正式 remediation Worker Session
`019ffa87-32c7-7433-bdd5-1e017265fb17` 使用 `gpt-5.6-luna` / reasoning `max`，
启动时独立可见、可恢复、live `active`，`uid=0(root)`、`HOME=/root`、
`CODEX_HOME=/root/.codex`、danger-full-access / unrestricted filesystem、permission
profile disabled、approval never；独立 worktree `/root/.codex/worktrees/77ea/xui` clean
detached `HEAD=64ba638ac5abfd4e8398989d5484009febb4da2d`，local/remote/PR head 同值，fresh
`origin/main=d546eda0d19b8821c4e4643a4d93fd67bd71d2da`，GitHub auth 为 `wcyws`。

same-PR remediation commit `f727182466e92d2fcd99ffcf8b0d5a013c90e2da` 只修改
`create.go`、`create_test.go` 与本任务说明：删除四组 speculative machinery 及对应 excess
tests，保留明确输入校验、一次 opaque ID、exact-once repository Create、exact returned entity、
ID/repository ordinary exact cause、failure zero Node 与 safe success log。Worker focused 与
combined nodes/store/app、gofmt、diff-check、exact five-path audit 全部 PASS，terminal
Standards/Spec `0/0`；Worker 已由 PM 接受并归档，当前无 Active Worker。

PM fixed-head acceptance fresh 证据：nodes `TestNodeCreator` PASS（`0.010s`），store
`TestRepositoryCreate|TestRepositoryGet` PASS（`0.034s`），app migration reopen PASS
（`0.018s`），同范围组合 PASS（nodes `0.010s` / store `0.073s` / app `0.013s`）；
touched Go `gofmt -l` empty，baseline `git diff --check`、exact five paths、speculative
machinery absence 与 local/remote alignment 均 PASS。修改链为 `CreateNodeInput -> validate ->
one opaque ID -> one Node -> exact-once C01-F06 Create -> exact returned Node -> safe
NODE_CREATED`，无相邻 scope。本次只追加 README/Worker note acceptance docs sync；PR #312
最终 delivery head 以 live metadata 为准，PM 不 merge、不关闭 Issue、不启动相邻 Function。

## PM prompt correction recorded

PM 已纠正 Worker prompt 中错误的 `docs/routes/WORKER_INDEX.md` 路径；该文件不在当前 checkout
中，不构成 blocker，也未创建替代 route 文件。实际 Worker 路由遵循 `docs/README.md` 所引用的
task note，PM/Worker 生命周期规则来自实际存在的 `docs/routes/PM_INDEX.md`。

## Current remediation handoff

This formal Worker started from exact fixed head
`58ac3e72b0296e3d10e8199ef5eab10f05f2d8f1` in an independent clean detached worktree. It restored
only the Issue-required dependency stop in `CreateNode`: nil/typed-nil repository and missing ID
generator now return the existing unavailable/dependencies error before generator invocation. The
nil receiver case, generated-ID content fallback, dependency error scanning/wrapping, and any new
shared abstraction remain absent. Focused tests cover zero generator calls for nil/typed-nil
repositories and zero repository calls for a missing generator; valid/error/success behavior remains
covered by the existing suite.

## Final Spec P1 remediation acceptance

Supervisor 在 exact head `58ac3e72b0296e3d10e8199ef5eab10f05f2d8f1` 的 final re-review
判定 Standards `0`、Spec `1` P1：前一轮 remediation 误删了 Issue #311 明确要求的
nil/typed-nil repository 与 missing ID generator controlled stop。唯一 formal remediation
Worker Session `019ffa97-e421-7251-8cc0-fba95295ddf6` 使用 `gpt-5.6-luna` / reasoning
`max` / full access，从独立 clean detached worktree `/root/.codex/worktrees/2f22/xui` 的该
exact head 启动。same-PR commit `84d3655542256008ea3486a67d07425d2c91657d` 只在 generator
调用前恢复 repository nil/typed-nil 与 missing generator guard，并补充 generator/repository
zero-call focused assertions；nil receiver、generated-ID whitespace/content fallback、dependency
error-string scanning/wrapping 与 shared abstraction 保持不存在，普通 generator/repository error
继续 exact identity passthrough。Worker terminal Standards/Spec `0/0`，已归档。

PM fixed-head acceptance 在 product-equivalent head `84d3655542256008ea3486a67d07425d2c91657d`
独立完成：nodes `TestNodeCreator` PASS（`0.020s`），store
`TestRepositoryCreate|TestRepositoryGet` PASS（`0.033s`），app migration reopen PASS
（`0.016s`），同范围组合 PASS（nodes `0.019s` / store `0.038s` / app `0.019s`）；touched
Go `gofmt -d` empty，baseline `git diff --check` PASS，allowed paths 仍 exact five，local/remote/PR
head 对齐。Standards `0`、Spec `0`。Worker 在收到 PM STOP 前误将 active clean PM worktree
fast-forward 到已 push head；未造成脏文件或数据丢失，PM 此后禁止其继续跨 worktree 操作并接管
全部验收。PR #312 保持 Draft，Issue #311 与 tracking #38 保持 OPEN；docs-only sync 后不重复
产品测试，PM 不 merge、不关闭 Issue、不启动 C02-F09、router/process、相邻 Function 或 Zcode。

## Post-merge closeout

Supervisor 已将 PR [#312](https://github.com/wcyws/xui/pull/312) exact head
`e7f103687256e8c8367dcb35d43f1d45ad47be8d` 以 merge commit
`35a39cb8a570004090377651dceddf6af734aacc` 合入 `main`；Issue
[#311](https://github.com/wcyws/xui/issues/311) 已 CLOSED，tracking
[#38](https://github.com/wcyws/xui/issues/38) 保持 OPEN。Supervisor 在 exact merged main 运行
`go test -count=1 ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/app`
并 PASS，且 `main==origin/main==35a39cb8a570004090377651dceddf6af734aacc`。

所有 C03-F01 formal Workers 均已归档，live task list 无 Active Worker；Worker worktree 已回收。
远端产品分支 `pm02/c03-f01-create-node-311` 已由 GitHub 删除，旧本地产品分支在 clean、merged、
无未提交内容的状态下安全删除；PM worktree 已从 current `origin/main` 切换到独立 docs-only
closeout branch `pm02/c03-f01-create-node-311-closeout`。本 closeout 仅同步本 Worker note 与 PM02
README，不修改或重跑产品代码；next consumer C02-F09 保持 unstarted，不启动其他 Function，
不触碰 Zcode。
