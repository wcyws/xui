# C14-F03 — ValidateTransport(kind, config)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：为 PM06-owned 的 C14-F01 transport `Kind` / `Config` surface 建立第一个真实的 pre-render validity boundary。

包含的 Function ID：仅 `C14-F03`。

## 冻结合同

`ValidateTransport(kind, config)` 只校验当前已经合入的 C14-F01 types 能表达的字段，不渲染 Xray JSON，也不声称 final/full transport compatibility。

- Providers：package-owned `Kind`、`Config`，以及 `Raw` / `XHTTP` / `WS` / `GRPC` / `Hysteria` arms/defaults。
- Direct callers：严格为 C14-F04、C14-F05、C14-F06、C14-F07、C14-F08 → C14-F03。
- Direct callees：none。
- 输入 kind 必须是 `raw`、`xhttp`、`ws`、`grpc`、`hysteria` 之一，并且必须与 `config.Kind` 相同。
- 必须恰好有一个 matching settings arm 非 nil；matching arm 为 nil、存在多个 active arms 或 active arm 错误，必须产生 deterministic package-local findings。
- XHTTP mode 只接受空值、`auto`、`packet-up`、`stream-up`、`stream-one`。
- Hysteria 只接受 version `2`；UDP idle timeout 只接受 `0` 或 `2..600`。
- Findings 必须暴露稳定的 code/path 顺序，供后续 renderer 使用。

XMUX 无法由当前 C14-F01 `Config` 表达，归 C16 advanced-stream ownership；不得新增 XMUX field、扩展 C14-F01 types，或把本 Function 描述为完整兼容性校验。

Issue：[#337](https://github.com/wcyws/xui/issues/337)；PM tracking：[#298](https://github.com/wcyws/xui/issues/298)。

## 允许路径

- Product/tests：`internal/xraymodel/transport/**`。
- PM docs：`docs/pm/PM06/README.md` 与本 Worker note。
- GitHub：本 issue 与一个 implementation PR。

任何 PM05/其他 PM 路径、catalog/core/global docs 或跨 PM contract 变更都是 ownership blocker，必须停止实现并向 PM 报告。

## 必须证明

仅运行：

```text
go test -count=1 ./internal/xraymodel/transport
```

Focused tests 必须证明：

1. 每个 C14-F01 `CreateTransport` result 都能 clean validate。
2. unsupported/mismatched kind、nil matching arm、multiple active arms、wrong active arms 返回 deterministic package-local findings。
3. XHTTP 只接受冻结的五种 mode。
4. Hysteria 只接受 version 2 与 timeout 0 或 2..600。
5. finding code/path 有适合后续 renderer 的稳定顺序。

另对 touched Go files 运行 `gofmt -l`，并运行 `git diff --check`。不运行 full suite、coverage、broad lint 或 exact-Xray config tests。

## 明确排除

C14-F02 patch/set/clear/kind-switch；C14-F04..F09；C15/C16/C17；PM05 IR；security side/TLS/REALITY；keypair/cert；process/HTTP lifecycle；SSH/deploy/probe/snapshot/telemetry；schema/migration/router/UI；shared validation abstraction；aliases/case normalization；当前 C14-F01 types 之外的字段；Zcode assets。

## Worker lifecycle

- Worker Session：`019ffb7e-8ebc-7b43-9147-f08f952d32ee`
- PM Session：`019ffb7b-b057-7e43-bd17-9e9e55610e5b`
- Model/reasoning：`gpt-5.6-luna` / `max`
- Startup acceptance：`status=active`（independently visible/resumable）；`uid=1001(wcyws)`；`HOME=/home/wcyws`；`CODEX_HOME=/home/wcyws/.codex`；`filesystem=unrestricted`；`sandbox=danger-full-access`；`approval=never`；`access=full`。
- Worktree：`/home/wcyws/.codex/worktrees/ca0f/xui`
- cwd：`/home/wcyws/.codex/worktrees/ca0f/xui`
- Branch：`codex/worker-c14-f03-validate-transport-337`
- Baseline：`origin/main@f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Startup Git/auth：fresh fetch 后 `HEAD`、`main`、`origin/main` 均为上述 baseline；`GitHub account=wcyws active`；`protocol=HTTPS`；`scopes=gist/read:org/repo`；worktree clean 后开始本任务。
- Recovery：PM correction 已授权本 Worker 在唯一 allowed path 创建此 note；不创建 replacement session/branch。

## 交付结果

- Implementation commit：`60e9cbc`（`feat(pm06): implement transport validation`）。最终发布 head 以本分支推送后的 tip 与 PR 记录为准。
- Changed paths：`internal/xraymodel/transport/validation.go`、`internal/xraymodel/transport/validation_test.go`、`docs/pm/PM06/README.md`、本 Worker note；未触及其他路径。
- Focused proof：`go test -count=1 ./internal/xraymodel/transport` PASS；touched Go `gofmt -l` 无输出；`git diff --check` 无输出。
- Terminal PM fixed-head review：在 `8dc8b40515414cf511d4de59a0c549f28cc1c463`，Standards 0 findings、Spec 0 findings；旧 fixed head 的 2 个 P2 documentation findings 均已修复；product code/tests unchanged。该结论由 PM 提供，不是 Worker 自审替代。
- Supervisor-gate compatibility snapshot：该 fresh fetch 已证明 `origin/main@02890a4d08721ce7aa4ccb42d940522c26b31ac2`；reviewed head `8dc8b40515414cf511d4de59a0c549f28cc1c463` 及其 docs-only evidence sync 与该 snapshot 兼容，PR 当时为 `CLEAN / MERGEABLE`。
- PM compatibility snapshot（`2026-08-13T23:04:09+08:00`）：该时点观察到 live `origin/main@90c87b67f244011f2f536a8679ee86deaa0cf014`，以及 branch/PR tip `eb499d4ba3badc787562486634de811b6a67a99b`；PR 观察为 `CLEAN / MERGEABLE`。这是交接时点快照，不是 enduring current/new-main claim。
- Spec proof：PM terminal fixed-head review 为 0 findings；所有 C14-F01 constructor results clean；结构 findings、精确 XHTTP mode 集合、Hysteria 版本/timeout 边界、code/path 排序均有 focused tests。
- Provider/callers：`Kind` / `Config` 与五个 settings arms/defaults 来自 C14-F01；C14-F04、F05、F06、F07、F08 是唯一声明的 direct callers；本实现没有 product direct callee、没有 renderer/IR/外部副作用。
- Lifecycle：`ValidateTransport` 是纯内存、只读输入、返回稳定 `ValidationReport`；Worker Session `019ffb7e-8ebc-7b43-9147-f08f952d32ee` 在唯一分支完成，无 replacement session/branch；PM Session `019ffb7b-b057-7e43-bd17-9e9e55610e5b`。
- Known limits/debt：XMUX 不可由当前 C14-F01 `Config` 表达，留给 C16；不包含 aliases/case normalization、C14-F01 之外字段、Xray JSON renderer、full/final compatibility、full suite、coverage 或 exact-Xray config tests。
- Blocker/debt：无产品 ownership blocker；产品代码/tests unchanged，无新增 debt。
- Delivery：唯一产品 PR [#338](https://github.com/wcyws/xui/pull/338) 标题为 `[PM06][C14-F03] Implement ValidateTransport(kind, config)`，正文包含 `Closes #337`、`Refs #298`、final head、changed paths、tests、known limits 与 debt；该 PR 已按下方 Supervisor acceptance 合并，本次 docs-only closeout 不改变产品代码。

## Supervisor acceptance 与 lifecycle closeout

- Supervisor accepted head：`3282bb765bee82a15713bfdee73cafa72257271c`；独立 fixed-head review 为 Standards 0 / Spec 0。
- Merge：PR [#338](https://github.com/wcyws/xui/pull/338) 已于 accepted head 合并，merge commit / merged `main` 为 `f9a5faadc7c6e7af7a82b81236831d7405444a7c`；Function Issue [#337](https://github.com/wcyws/xui/issues/337) 已关闭/completed。
- Supervisor post-merge proof：`go test -count=1 ./internal/xraymodel/transport` PASS；`main == origin/main@f9a5faadc7c6e7af7a82b81236831d7405444a7c`，worktree clean。PM closeout 不重复运行产品测试。
- Worker lifecycle：同一 Worker Session `019ffb7e-8ebc-7b43-9147-f08f952d32ee` 已归档；归档前 worktree clean，Worker head 为 merged-main 祖先；独立 worktree `/home/wcyws/.codex/worktrees/ca0f/xui` 已安全移除，本地 Worker branch 已删除，远端 Worker branch 已不存在；无 replacement Worker。
- PM closeout：唯一分支 `codex/pm06-c14-f03-closeout` 与 Ready docs-only PR [#378](https://github.com/wcyws/xui/pull/378) 仅修改 `docs/pm/PM06/README.md` 与本 note；只运行 `git diff --check` 和 exact-path verification，不修改产品代码、不运行产品测试、不合并 closeout PR、不启动下一 Function。
