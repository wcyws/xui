# N04-F03 — StopActive

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current

- 状态：已交付并完成产品生命周期收口；无 Active Worker。
- exact Session/task ID：`01a02eed-0dc4-7763-9a55-683f2b17465e`
- 模型：`gpt-5.6-luna`；reasoning：`max`。
- Linux 用户/HOME：`capi` / `/home/capi`。
- 权限：filesystem `unrestricted`；approval `disabled/never`；uid `1002`，gid `0`，groups 包含 `sudo`，具备所需 root 级系统操作能力。
- cwd/worktree：`/home/capi/.codex/worktrees/b802/xui`。
- 产品 baseline：`fb0c70c434483035e24522fccd6d8d5f8008e038`。
- 产品分支：`pm08/n04-f03-stop-active-695`，已从远端和本地删除。
- Function Issue：[#695](https://github.com/wcyws/xui/issues/695)，已关闭。
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)。
- startup branch/head：startup exact head `e0a7683c0b017e8f5e57c77ee86ff286f5aba77a`；该 head 仅包含 Worker 启动文档提交，领先产品 baseline 一提交。
- PR：[#696](https://github.com/wcyws/xui/pull/696) 已合并，merge commit `11d1797b4e23245f8ffa812936fd884e30471949`。

## Ready handoff

- exact implementation head：`3c14cd61ae2c37467dfdb2af6cb81aa94cbc32f9`。
- API：`(*RuntimeStatusProvider).StopActive(ctx) (RuntimeStatus, error)`；先执行 `systemctl stop xray.service`，成功后直接复用 `GetRuntimeStatus(ctx)` 返回 stop 后可观察状态。
- stop 失败返回零值并保留真实 cause，错误包含 `module=xray function=StopActive unit="xray.service" phase=stop`；status 阶段失败原样保留既有 `GetRuntimeStatus` 的 cause/context。
- 已 inactive 服务遵循真实 systemd stop 成功语义；不增加 retry/fallback。唯一运行副作用是请求停止固定 `xray.service`；不修改 Slot metadata、DB、symlink 或其他状态。
- changed paths（严格 allowlist）：`internal/node/xray/stop_active.go`、`internal/node/xray/stop_active_test.go`、`docs/pm/PM08/README.md`、本文件。
- 验证：`gofmt`、`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、`git diff --check`、严格 allowlist 均通过；focused fake-runner tests 覆盖 exact stop、stop→status、stop/status cause/context 和 already-inactive success，不触碰真实 host systemd/Xray。
- review：fixed point `025a39b673ed947e37506a2a235e2a2cc42c3e67`；Standards 无 hard finding，Spec 无 finding；Standards 仅记录 operation-specific error formatter 重复的低风险 judgement call。
- PR body 已关联 `Closes #695` 与 tracking `#41`；无 planned technical debt。

## PM 验收与收口

- accepted head：`0cdff0539d477966b5f8ebfd2bf3e76abd23469d`；产品 merge commit：`11d1797b4e23245f8ffa812936fd884e30471949`。
- Standards：0 hard findings；1 个低风险 duplicated contextual-error formatting judgement call，按最小修改原则不为两个 operation-specific message 增加抽象。Spec：0 findings。
- PM fresh 验证：`go test -count=100 ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check`、严格四路径 allowlist，全部通过。
- 生命周期：#695 CLOSED；唯一 Worker Session `01a02eed-0dc4-7763-9a55-683f2b17465e` 已归档；clean Worker worktree 已回收；远端和本地产品分支已删除。未启动下一 Function。

## 任务

只实现 N04-F03 `StopActive()`：P0 对固定单元 `xray.service` 执行真实 systemd stop，随后通过已完成的
N04-F05 状态能力返回可观察 `RuntimeStatus`。不得修改 Slot metadata。

## 接口与调用关系

- 输入：provider/context 之外无业务输入。
- 输出：stop 成功后的 `RuntimeStatus`。
- active catalog direct callee：无；实现可在同包内最小复用现有 `RuntimeStatusProvider.GetRuntimeStatus(ctx)`
  作为已交付的可观察状态能力，不新建共享 contract。
- 后续 direct caller：N07-F04 `ActivateSlot(target)`；本任务不实现该调用方。
- production 固定控制 `xray.service`；停止已经 inactive 的服务按真实 `systemctl stop` 成功语义处理。
- stop 失败不查询或伪造结果；错误保留真实 cause，并包含 module/function/unit/phase。
- stop 成功后 status 查询失败，保留 status cause，并由既有 N04-F05 错误提供其 module/function/unit/phase。

## 允许路径

- 产品与测试：`internal/node/xray/**`
- PM current：`docs/pm/PM08/README.md`
- Worker current/history：`docs/pm/PM08/workers/n04-f03-stop-active.md`

禁止修改 `PRODUCT`、`STATUS`、catalog、user docs、共享 contract、全局配置/schema、production consumer
或其他 PM 路径。若实际实现必须越界，立即停止并向 PM08 报告精确路径、原因和影响，不自行扩权。

## 明确不做

不实现 StartSlot、Restart/reload、stats、user mutation、Slot DB/symlink/metadata、deployment、Agent wiring、
compiler、sing-box adapter、第三 Core registry；不增加配置、retry、fallback、复杂抽象或低概率理论防御；
不得调用真实 host systemd/Xray。

## 验证与完成证据

- 测试以 fake command/status facts 证明 exact `systemctl stop xray.service`、stop 成功后返回状态、stop failure
  保留 cause 与上下文、已经 inactive 时成功；测试不得触碰真实 systemd/Xray。
- 通过 exported provider API 的 caller-shaped test 证明 stop → status 数据流。
- `gofmt`、`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`。
- 列出 exact changed paths，证明严格 allowlist、调用链、数据流和 Slot metadata 无修改边界。
- Worker 提交并推送唯一分支，创建唯一非 Draft PR；PR 同时关联 #695 与 tracking #41。PM08 在固定 head
  做 Standards + Spec 双轴 review，所有返修继续使用同一 Worker/分支/PR。

## 文档责任与历史

Worker 在本文件保存 Session、实现、测试、PR、提交和收口前证据，并同步 PM08 README 的 Active Worker/
Ready 状态；按相关性去重、修正过时 current。启动时依唯一链读取 `docs/README.md`、用户要求/对话索引、
archive 索引、Worker 本文件，再读 route 指定的 DELIVERY/GITHUB/PRODUCT、PM08 current、active catalog 中
N04-F03/N07-F04 与代码事实。需要展开的历史仅限 N04-F03/Xray runtime 当前冲突，以及
`docs/archive/2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md` 和 N04-F05 Worker current；不得读取 Zcode。
需要跨出允许文档路径迁移历史或更新索引时，只把精确位置与建议交给 PM08，不自行修改。

## 冲突

当前无。任何 current 文档、代码、GitHub 或产品语义冲突均立即报 PM08，不自行猜测。
