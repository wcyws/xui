# Wave 2 下一切片复核（2026-08-08）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## 结论

从 `origin/main` `371433c413880a9b70495630c59b44bce70253f5` 唯一启动 PM00 `C01-F01 Migrate(ctx)`。这是单 Function Worker，不与 `C01-F02 WithTx`、`C00-F02 OpenControllerDB` 或 `C00-F03 RunControllerMigrations` 合并。

它先建立 Controller SQLite 的共享 migration seam，使 PM02 Node/Credential、PM04 Client/Binding、PM17 Draft/Revision 后续只提供各自 migration 定义，不各自创建 `schema_migrations`、runner、DB lifecycle 或 driver policy。

## 可复制任务契约

- Function ID / PM：`C01-F01` / PM00。
- 直接依赖：Go `database/sql`、现有 PM00 errors/result contract；无业务 PM 前置。SQLite driver 固定使用 CGO-free `modernc.org/sqlite@v1.54.0`，只由 PM00 core 引入，避免各领域选择不同 driver。
- 允许路径：`internal/controller/store/core/**`、`migrations/controller/core/**`、为 SQLite driver 必需的 `go.mod`/`go.sum`、`docs/pm/PM00/**`。
- 禁止路径：`internal/controller/store/{nodes,credentials,clients,drafts}/**`、`migrations/controller/{nodes,credentials,clients,drafts}/**`、`internal/node/**`、`migrations/node/**`、`internal/xraymodel/**`；不得实现 `C01-F02`、`C00-F02`、`C00-F03` 或领域 schema。
- 最小 interface：PM00 core 接受显式注入的 `*sql.DB` 与 migration 列表；每项至少有稳定正整数 version、name 和在 `*sql.Tx` 上执行的 up function；`Migrate(ctx)` 按 version 顺序只执行未应用项，并返回 applied/current version 的 `MigrationReport`。core 唯一拥有 migration metadata table；领域 PM 后续只贡献 migration 列表，由 Controller composition root 汇总，不允许 core 反向 import 领域包。
- 行为底线：重复运行幂等；重复/非法 version 在写入前失败；单项 migration 与版本记录同事务提交，失败回滚该项且错误保留 version/name/cause；尊重 context cancellation；不实现 down migration、备份/恢复或业务 repository。
- Reference：不需要项目 Reference。不要为本任务读取 Remnawave 或 Xray；依据 `docs/core/ARCHITECTURE.md`、catalog 的 `C01-F01` contract、[`database/sql`](https://pkg.go.dev/database/sql) 与 [`modernc.org/sqlite@v1.54.0`](https://pkg.go.dev/modernc.org/sqlite@v1.54.0) 即可。
- 完成证据：临时 SQLite 上证明首次按序应用、重跑 no-op、失败项回滚、重复 version 拒绝、关闭重开后版本持久；`gofmt`、`git diff --check`、focused `go test`、`go vet`、`go test -count=1 ./...` 全通过；PR/Worker issue/PM README 同列 `C01-F01`。

## 候选比较与暂缓原因

- PM08 `N04-F02 StartSlot` 暂不启动：直接调用 `N04-F05 GetRuntimeStatus`，且 Slot 生命周期仍等待 PM01 Node state core；不能把二者伪装成一个单 Function。
- PM08 `N04-F05 GetRuntimeStatus` 可独立实现，但当前只推进 Node Xray 一条支线；先做 Controller migration seam 可同时解除三个 Wave 2 Controller 领域的基础设施争用。
- PM01 `N03-F01 OpenStateDB` + `N03-F02 MigrateStateDB` 是随后应评估的 Node provider 最小组，但当前直接 consumer 主要是 PM08，杠杆低于 Controller core。
- PM03 `C05-F01 Dial` 已具备 PM02 `AuthMaterial` 输入，可在无 Store 情况下启动；但 Node 尚无持久 inventory，先做它不会消除三个 Controller Repository 的共同 blocker。
- PM06 `C14-F01 CreateTransport` 不依赖 Store/State，但它只是完整 compiler 的首个字段工厂；当前不如 persistence seam 接近可运行的 Node/Draft/Client 主链。
- PM02 `C04-F05 MaskCredential` 同样可启动，但只补局部纯函数，不解除 Credential Repository blocker。

## 现场证据

- worktree 可写，`sudo -n true` 成功；当前用户 `wcyws`，主机 `devbox`。
- 本地 HEAD 与 `origin/main` 均为 `371433c413880a9b70495630c59b44bce70253f5`；worktree 无产品改动。
- GitHub 无普通功能 Open PR；仅 PR #14/#15 Dependabot。PM00/PM01/PM02/PM08 均无 Active Worker。
- `go test -count=1 ./...` 在 8 个实际 package 全部通过。
- 固定 Xray checkout 为 `/work/xui/reference_projects/Xray-core` detached `5ca6f4b7d4dc20a881d4330e498892697627ec0c`（tag `v26.7.28`）；本次任务不消费它。
