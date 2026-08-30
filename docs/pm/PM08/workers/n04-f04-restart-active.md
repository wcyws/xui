# N04-F04 — RestartActive

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current

- 状态：已交付并完成产品生命周期收口；无 Active Worker。
- 产品 baseline：`b5ced4c6df08026e4bfd51a284864116fb640baa`。
- 产品分支：`pm08/n04-f04-restart-active-698`，已从远端和本地删除。
- Function Issue：[#698](https://github.com/wcyws/xui/issues/698)，已关闭。
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)。
- startup branch/head：`pm08/n04-f04-restart-active-698` / `b2807f4e25f307cd548087f9f8f24d389a9d5e1d`；本地与 `origin` 均精确指向该 head。
- Worker Session、模型、权限、cwd/worktree：`01a02f07-9616-7ac1-915d-25d392993ff1`（已归档），`gpt-5.6-luna` / `max`；Linux `capi` / `/home/capi`；filesystem `unrestricted`、approval `disabled/never`；uid `1002`、gid `0`、groups `root uucp sudo`；原 worktree `/home/capi/.codex/worktrees/601d/xui` 已在确认 clean 后回收。
- PR：[#699](https://github.com/wcyws/xui/pull/699) 已合并；accepted head `7f8162da9a632150de108c06f527c5b06d397052`；merge commit `b7fcf94381192443ef37b6763ed099b76a3c4b16`。

## 启动验收证据

- 首次 fresh gate：本 Worker worktree `/home/capi/.codex/worktrees/601d/xui` 为 detached `HEAD`，HEAD=`b2807f4e25f307cd548087f9f8f24d389a9d5e1d`；目标分支当时由 PM08 app-owned worktree `/home/capi/.codex/worktrees/a4ca/xui` 占用，因此按规则停止并报告 PM08；未修改文件、未创建替代分支、未触碰真实 systemd/Xray。
- PM08 修复后 fresh gate：PM08 将 `/home/capi/.codex/worktrees/a4ca/xui` 切回同一 head 的 detached worktree，未删除 worktree；目标分支不再被占用。本 Worker 随后在同一 Session/worktree checkout 既有 `pm08/n04-f04-restart-active-698`，当前 status 为 clean、tracking `origin/pm08/n04-f04-restart-active-698`，HEAD 与 local/origin 均为 `b2807f4e25f307cd548087f9f8f24d389a9d5e1d`。

## 实现与 Ready 证据

- 提交分层：`d85ccd4b09cecd84cc748e23981b4200dc877371` 为 implementation code commit，`ad5ff47702bb82e63f1a2bdf54e38bdbeea7a505` 为 prior Ready-evidence 文档提交，`4bac991091a023e91c9e097672e2929fc9bd4f73` 为首次 PM reviewed handoff head，文档返修后的 accepted/PR head 为 `7f8162da9a632150de108c06f527c5b06d397052`。固定 startup head `b2807f4e25f307cd548087f9f8f24d389a9d5e1d` 做最终 review；PR [#699](https://github.com/wcyws/xui/pull/699) 已合并。
- API/数据流：`(*RuntimeStatusProvider).RestartActive(ctx)` 通过既有 `runner.Output` exact 执行 `systemctl restart xray.service`；成功后直接调用 `GetRuntimeStatus(ctx)` 并返回其 `RuntimeStatus`。restart 失败返回零值、`%w` 保留 cause，错误含 `module=xray/function=RestartActive/unit="xray.service"/phase=restart`；status 失败原样保留 N04-F05 cause/context。
- focused 证据：`go test ./internal/node/xray`、`go test -count=100 ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、`go vet ./internal/node/xray` 全部通过；测试覆盖 exact restart、restart→status 顺序、RuntimeStatus 数据流、restart failure 无 status、cause/context 保留及 status failure context 保留。
- 全量证据：`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check b2807f4e25f307cd548087f9f8f24d389a9d5e1d...HEAD` 全部通过；测试只使用注入 fake seam，未调用真实 systemd/Xray。该 fixed-point diff-check 覆盖 startup head 到当前提交的完整变更。
- 双轴 review（fixed point `b2807f4e25f307cd548087f9f8f24d389a9d5e1d`）：Standards `0` hard findings、`1` 个非阻塞 duplicated-code judgement call；Spec `0` findings。重复的 runtime wrapper/fake 与 `StopActive` 同形，但按最小实现原则不抽象。
- 当前 changed paths 严格为：`internal/node/xray/restart_active.go`、`internal/node/xray/restart_active_test.go`、`docs/pm/PM08/README.md`、本 Worker current；未修改 caller、shared contract、schema/config、Slot/DB/symlink、deployment、Agent、compiler 或其他 PM 路径。

## PM 验收与收口

- 最终 fixed-head review：Standards 0 hard findings、1 个低风险 duplicated-code judgement call（不建议为相邻薄 adapter 增加抽象）；Spec 0 findings。
- PM fresh 验证锚定 accepted head `7f8162da9a632150de108c06f527c5b06d397052`：focused `-count=100`、race、affected/full vet、`go test -count=1 ./...`、gofmt、fixed-point diff-check 与严格四路径 allowlist全部通过。
- 生命周期：产品 PR #699 已合并为 `b7fcf94381192443ef37b6763ed099b76a3c4b16`；#698 CLOSED；唯一 Worker Session 已归档；clean Worker worktree 已回收；远端/本地产品分支已删除。未启动下一 Function。

## 任务

只实现 N04-F04 `RestartActive()`：P0 对固定单元 `xray.service` 执行真实 systemd restart，随后通过已完成的
N04-F05 `RuntimeStatusProvider.GetRuntimeStatus(ctx)` 返回可观察 `RuntimeStatus`。

## 接口与调用关系

- 输入：provider/context 之外无业务输入。
- 输出：restart 成功后的 `RuntimeStatus`。
- direct callee：N04-F05 `GetRuntimeStatus(ctx)`。
- 后续 direct callers：N04-F09 `ReplaceHysteriaUsers(config)`、N09-F06 `ReloadXrayAfterRenew()`；本任务不实现调用方。
- production 固定控制 `xray.service`；restart 失败不继续查询或伪造结果。
- restart 失败保留真实 cause，错误包含 module/function/unit/phase；status 失败保留既有 N04-F05 cause/context。

## 允许路径

- 产品与测试：`internal/node/xray/**`
- PM current：`docs/pm/PM08/README.md`
- Worker current/history：`docs/pm/PM08/workers/n04-f04-restart-active.md`

禁止修改 `PRODUCT`、`STATUS`、catalog、user docs、共享 contract、全局配置/schema、production consumer
或其他 PM 路径。若实际实现必须越界，立即停止并向 PM08 报告精确路径、原因和影响，不自行扩权。

## 明确不做

不实现 StartSlot、StopActive 返修、reload 独立语义、stats、user mutation、Slot DB/symlink/metadata、
deployment、Agent wiring、compiler、sing-box adapter、第三 Core registry；不增加配置、retry、fallback、
多层异常或低概率理论防御；不得调用真实 host systemd/Xray。

## 验证与完成证据

- 测试通过既有 fake command seam 证明 exact `systemctl restart xray.service`、restart → status 顺序、返回状态、
  restart failure 保留 cause/context 且失败后不调用 status；不得触碰真实 systemd/Xray。
- 通过 exported provider API 的 caller-shaped test 证明 restart → status 数据流。
- `gofmt`、focused 重复测试、`go test -race -count=1 ./internal/node/xray`、affected `go vet`、
  `go vet ./...`、`go test -count=1 ./...`、`git diff --check`。
- 列出 exact changed paths，证明严格四路径 allowlist、调用链、数据流和 Slot/consumer 无修改边界。
- Worker 提交并推送唯一分支，创建唯一非 Draft PR；PR 同时关联 #698 与 tracking #41。PM08 在固定 head
  做 Standards + Spec 双轴 review，所有返修继续使用同一 Worker/分支/PR。

## 文档责任与历史

Worker 在本文件保存 Session、实现、测试、PR、提交和收口前证据，并同步 PM08 README 的 Active Worker/
Ready 状态；按相关性去重、修正过时 current。启动时依唯一链读取 `docs/README.md`、用户要求/对话索引、
archive 索引、Worker 本文件，再读 Worker route 指定的 DELIVERY/GITHUB/PRODUCT、PM08 current、active catalog
中 N04-F04/N04-F05/N04-F09/N09-F06 与实际代码。需要展开的历史仅限 N04 runtime 事实冲突、
`docs/archive/2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md`、N04-F05 与 N04-F03 Worker current；不得读取 Zcode。
需要跨出允许文档路径迁移历史或更新索引时，只把精确位置与建议交给 PM08，不自行修改。

## 冲突

当前无。任何 current 文档、代码、GitHub 或产品语义冲突均立即报 PM08，不自行猜测。
