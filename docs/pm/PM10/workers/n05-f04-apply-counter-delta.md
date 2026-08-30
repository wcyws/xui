# N05-F04 — ApplyCounterDelta

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：`N05-F04 ApplyCounterDelta(scope, delta)`

目标：在 PM10 域内实现最薄的 traffic service/adapter，把 exact scope 与 directional delta 交给既有
`N03-F12 CounterRepo.AddDelta`，并返回 repository 已提交的 `TrafficCounter`。

包含的 Function IDs：仅 `N05-F04`。

输入/输出与调用接口：

- 输入：既有 `internal/node/state/counters.TrafficScope` 与 `TrafficDelta`，或在不复制 schema 的前提下由
  traffic 层精确构造这两个类型。
- 输出：既有 `counters.TrafficCounter`。
- 唯一直接 caller：未来 `N05-F01 CollectTrafficOnce`；本任务不实现 caller。
- 唯一直接 callee：已完成的 `N03-F12 CounterRepo.AddDelta(scope, delta)`。

主要代码路径：`internal/node/traffic`；provider 位于 `internal/node/state/counters`。

允许修改的代码路径：`internal/node/traffic`；只有 fresh 代码证明最小 seam 无法在该路径闭合时，才可修改
`internal/node/state/counters`，并先向 PM10 报告具体原因。不得修改其他代码路径。

允许修改的文档路径：本文件与 `docs/pm/PM10/README.md`。仅在出现直接相关且确需迁移的历史内容时，才可
修改对应 PM10 route/index/archive 条目，并同步 archive 索引；不得修改 Supervisor-owned
`docs/core/STATUS.md` 或 `docs/user/SUPERVISOR_REMINDER.md`。

需要保持的错误/日志行为：优先直接保留 `CounterRepo.AddDelta` 的 domain error identity、cause/context 与
成功 debug event；不要为同一操作增加重复 wrapper 或日志。只有 fresh 现有风格证明 service 必须拥有独立
错误/日志 identity 时，采用最小 wrapper 并先向 PM10说明依据。无重试、无多层捕获、无理论性校验。

Reference 文件：无；current catalog 与已有 provider 足够。不要读取或管理 Zcode。

完成后如何证明行为：focused `go test -count=1` 与 `go vet`；至少一个真实
traffic-service-to-SQLite-counter-repository 集成测试，证明 exact scope/delta 到达 N03-F12、total 与 cycle
usage 持久化且返回 committed counter；同时证明 provider 错误 identity/cause 不丢失。执行 gofmt 与 fixed-head
diff/path check。全仓测试如仅复现既有 root permission-probe baseline failure，记录对比证据即可。

修改链路、调用关系与数据流闭环：未来 N05-F01 构造 scope/delta → 本 N05-F04 调用 N03-F12 → SQLite
原子更新 total/cycle → 本 N05-F04 返回 committed `TrafficCounter`。本任务至少以真实 service-to-repository
集成证据闭合后半链，不用 fake/no-op 替代 repository。

GitHub PM issue / Worker issue：tracking #715 / Function Issue #746。唯一产品分支：
`pm10/n05-f04-apply-counter-delta-746`；只创建一个产品 PR并关联二者，修复继续推同一 branch/PR。

允许的临时变通和后续技术债：无。出现合同、错误 identity、ownership、shared schema 或允许路径真实歧义，
立即报告 PM10；只有改变产品方向、扩大授权或跨 PM 冲突才由 PM10 上报 Supervisor。

不在本任务处理：N05-F01、scheduler/Agent wiring、QueryStats、parser/delta/node-usage provider 修改、raw
baseline/boot identity 更新、counter reset、quota/enforcement、Controller、shared migration composition、
无需求抽象/配置/重试/防御矩阵、Zcode。

文档整理：本文件保留 Function current 与证据；Worker 在关键节点整理本文件和 PM README 中本任务相关
内容，按相关性去重而非只追加。只有内容确实转为历史时才迁移并同步 archive 索引。

上下文规则：从系统实际分配 cwd 的 `docs/README.md` 严格走唯一启动链，读取 Worker route、本任务 current、
PM10 README、DELIVERY/GITHUB，以及 catalog 中 N05-F04/N03-F12/N05-F01 精确行；archive/source 只按点名
片段使用。只在 Codex 创建流程实际分配的 cwd/worktree 工作，不得切换或修改共享 `/work/xui`。

文档冲突：fresh active catalog/current PM10 authoritative；source 中 PM04/PM00 ownership 是历史线索，不
改写 source。若 fresh 事实冲突，停止扩张并向 PM10报告路径、影响与待裁决项，不自行猜测。

## Worker handoff

- 状态：startup validation PASS；唯一正式 Worker Session `01a03276-ad6b-71c1-ad2c-1c935e53971a`
  （`gpt-5.6-luna` / `max`）在启动验收时 fresh 显示 `active`，实际 worktree 为
  `/root/.codex/worktrees/3ab2/xui`。未创建第二 Worker、Reviewer 或其他 Function。
- 环境/Git：当前用户 `root`（uid/gid `0:0`），使用自己的 `HOME=/root`、`CODEX_HOME=/root/.codex`；
  filesystem 为 unrestricted、permission profile 为 `danger-full-access`、approval 为 `never`，具备 root
  级能力。allocated checkout 保持 detached，HEAD 与唯一远端分支
  `pm10/n05-f04-apply-counter-delta-746` 在实现提交时同为 `b5a958d9`；Worker 整理 current 后的最终 handoff
  head 为 `233617a4df707c00b67881277678057ed137d96d`。本地 branch 由 PM worktree 占用，未切换或 reset。
- 实现：在 `internal/node/traffic/counter_service.go` 增加 `CounterService`；
  `NewCounterService` 注入现有 `*counters.CounterRepo`，`ApplyCounterDelta(scope, delta)` 直接调用并返回
  `CounterRepo.AddDelta` 的 committed `counters.TrafficCounter`，不增加 wrapper、日志、重试或输入校验。
- 证据：`internal/node/traffic/counter_service_test.go` 使用真实 SQLite、现有
  `migrations/node/traffic` 和 `counters.NewCounterRepo`，验证 exact scope/directional delta、total/cycle
  持久化与 committed return；未迁移 DB 场景验证 provider DomainError 的 code、operation 和 wrapped cause
  仍可观察。focused `go test -count=1`、focused `go vet` 和 gofmt 已通过。
- baseline：`origin/main@01fcaa572f1409dfad88f35a890658d39d99af18`；focused baseline 通过；全仓仍只复现
  `internal/node/ipc/common` 的既有 root permission-probe 失败，未扩大范围。
- Worker 交接点：Function Issue #746 与 tracking #715 当时保持 OPEN，exact branch 只有一个且尚无产品 PR；
  实现与最小证据已提交于 `b5a958d9`，随后由 PM10 按下节完成 acceptance 和 lifecycle closeout。

## PM acceptance and closeout

- 最终 accepted product head：`8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc`；独立 Standards 复核为
  `0 hard / 0 smell`，独立 Spec 复核为 `0 findings`。首轮三个 current 文档 finding 均在同一 branch 修复。
- 产品交付：唯一 PR [#747](https://github.com/wcyws/xui/pull/747) 已合并为
  `b647199092504ec06691835f81097ae32960bbdd`；Function Issue #746 已由 `Closes #746` 自动关闭，tracking #715
  保持 OPEN。
- merged-main 数据流：N05-F01（未来 caller）→ `traffic.CounterService.ApplyCounterDelta` →
  `counters.CounterRepo.AddDelta` → SQLite 原子更新 lifetime total/cycle usage → 返回 committed
  `TrafficCounter`；本任务只完成 caller 之后的 service-to-repository 真实链，不宣称 N05-F01 已实现。
- lifecycle：正式 Worker Session `01a03276-ad6b-71c1-ad2c-1c935e53971a` 已归档；clean allocated worktree
  `/root/.codex/worktrees/3ab2/xui` 已回收；产品远端 branch 由 GitHub 自动删除，本地产品 branch 已删除。
- 遗留：无功能技术债或临时变通。N05-F01 的最后一个 provider 依赖已解除，但本轮不启动下一 Function；
  Zcode 未读取或管理。
