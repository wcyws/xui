# C00-F04/C00-F05 Controller startup seam review

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

- Reviewer Session：`019fefea-040e-7463-9455-6b55d97c3d4a`
- GitHub：[Issue #169](https://github.com/wcyws/xui/issues/169) / [PR #170](https://github.com/wcyws/xui/pull/170)
- Branch：`codex/reviewer-c00-f04-f05-startup-seam`

## 检查范围

- `main@0e9070bae464e7bdcaede90e383e3739e7705f18` 的 C00-F04、C00-F05、C02-F01、C22-F01 active contracts、ownership 和 direct edges；
- PM00/PM09 边界，以及 `internal/controller/app`、`internal/controller/httpapi/router.go`、现有 credential service/repository constructors、`cmd/` 与 `web/` 的真实状态；
- immutable `docs/source/planning_v2.0/` 仅用于核对上述四个 Function 的原始合同和 WF-01，不修改。

## 真实证据

- `C02-F01 BuildRouter(Services)` 已存在，只接收五个 credential service seams 与 caller-owned SPA `http.Handler`，返回 `http.Handler`；它不构造 DB、repository、service、SPA filesystem、listener 或 process。
- `C00-F02 OpenControllerDB`、`C00-F03 RunControllerMigrations`、credential migrations/repository/five services 均已存在，可供 composition root 真实构造；`Controller`、C00-F04、C00-F05、Controller command、HTTP server adapter、telemetry package 与 `web/dist` 均不存在。
- active ownership 已把 C22-F01 从 legacy PM04 移到 PM09，active edge `C00-F05(PM00) -> C22-F01(PM09)` 正确；但 active C22-F01 仍是 `ScheduleNodePolling()` / output `无`，无法满足 C00-F05 的“任一组件失败终止启动”。
- C22-F02 及其 SSH/snapshot/store 链未实现。把 no-op/fake scheduler 接进 production，或由 PM00 实现 polling，都会制造错误完成状态。

## 结论

### 1. C00-F04 必须先于 C00-F05

C00-F05 的 logical input 是 `*Controller`，而该类型与构造函数当前不存在。C00-F05 不得临时接收散装 dependencies、在启动时重复构造 credential services，或用 nil/no-op polling 绕开 C00-F04/C22-F01。因此实现顺序固定为：

```text
C00-F04 minimal real composition
  -> C22-F01 real PM09 provider
    -> C00-F05 lifecycle integration
      -> later cmd/config/static-SPA process closure
```

这不是声明用户可访问 REST 已闭环。只有 config -> DB open -> migrations -> real codec/repository/five services -> concrete built-SPA handler -> BuildRouter -> HTTP server/lifecycle 全部由真实 command 接通后，才可声明 live REST。

### 2. PM00 拥有最小 consumer seam

C00-F04 的当前最小 `Dependencies` 只包含当前真实 composition 所需内容：

- caller-owned、已 open/migrate 的 `*sql.DB`；
- caller-owned real `credentials.SecretCodec`；
- caller-owned concrete SPA `http.Handler`；
- PM00-owned HTTP start/lifecycle seam；
- PM00-owned C22-F01 consumer seam。

PM00 的最小接口语义为：

```go
type HTTPServer interface {
    Start(context.Context, http.Handler) error
}

type NodePollingScheduler interface {
    ScheduleNodePolling(context.Context) error
}
```

名称可按现有 Go style 等价组织，但接口不得增加 registry、plugin、retry、event bus 或通用 lifecycle framework。`HTTPServer.Start` 的 context 是当前最小 lifecycle/cancellation boundary；C00-F06 的独立 shutdown contract 不在本次提前实现。

`Controller` 只保存：由 C00-F04 构造的五个 real credential services + injected SPA 所形成的 router inputs、HTTPServer、NodePollingScheduler。C00-F04 使用同一 DB 构造唯一 `storecore.NewTransactor(db)`、唯一 credential repository 和五个既有 service types；不打开/迁移/关闭 DB，不启动 server/polling，不调用 BuildRouter，不建立全局单例。

SSH、Compiler、TaskRunner 尚无本切片真实 consumer，不进入当前 active C00-F04 dependencies。未来只有真实 Controller capability 需要时才追加 concrete dependency；不得为匹配 legacy placeholder 预造抽象或 nil field。

### 3. PM09 保留 provider ownership

PM09 的 C22-F01 必须提供可满足上述 consumer seam 的真实 scheduler：`ScheduleNodePolling(ctx) error`。PM09 concrete scheduler 自己封装 node source、固定 default 30-second interval 与 C22-F02 poll dependency；PM00 不读取 node repository、不实现 timer/poll/offline 规则。

该 `error` 只表示 context/dependency/node-source/timer registration 等同步启动失败，使 C00-F05 能停止启动并保留 cause。后台单节点 poll failure 仍由 C22-F02 的 offline 语义处理，不把单节点失败升级为 Controller process crash。

C22-F01 实现时必须调用真实 injected C22-F02 provider；在 C22-F02 未可用前，不得以 no-op closure 作为 production provider接入 C00-F05。测试 double 只用于 focused behavior proof，不代表 production polling 已闭环。

### 4. C00-F05 的最小启动语义

C00-F05 使用 child context 绑定两个组件的生命周期：构造一次 C02-F01 handler，调用一次 C22-F01 scheduler，再把 handler 交给 HTTPServer Start。scheduler 同步失败时 HTTP 不启动；HTTP start/runtime 返回失败时取消 child context 并返回保留 cause 的 `APP_START` error。不得在此重建 repository/service、静态文件、SSH、event、CRUD 或错误分类。

## 最小 focused tests

### C00-F04

- 使用 migrated temporary SQLite、real SecretCodec、real repository/transactor/service constructors 与 injected SPA/server/scheduler，证明返回非 nil Controller 且五个 service seams 能通过同一 DB 完成最小 create/read/list/update/delete composition；BuildController 本身不启动 server/polling。
- table test 只覆盖 required dependency 缺失/typed-nil 与 valid composition，验证稳定 `APP_BUILD_COMPONENT` phase/cause；不做宽泛排列或全仓矩阵。

### C22-F01

- 受控短 interval/tick 下，给定两个 node IDs，每个只调 real-shaped injected C22-F02 seam；context cancellation 后不再调度。
- node-source、dependency 或 registration 同步失败原样/带 cause 返回；后台单节点 poll error 不终止其他 node scheduling，按 C22-F02 offline contract 交接。

### C00-F05

- scheduler success 时 HTTPServer 恰接收一次由现有 BuildRouter 产生的 handler，并用一条 credential route + SPA fallback smoke 证明 caller integration；scheduler/HTTP 各自只调用一次。
- scheduler startup failure 阻止 HTTP start；HTTP failure 取消 scheduler context；两条 error path 均验证 `APP_START` 与 cause。

现有 `TestBuildRouter` 继续证明 C02-F01；本次不重复扩张 router tests。

## PM/Wave 建议

- 下一 PM：PM00。
- 第一 Function/slice：C00-F04，只落地上述 Controller、Dependencies、两个 consumer seams 与五个 real credential service composition；不实现 C00-F05、C22-F01、command/config/server adapter/static filesystem。
- C00-F04 Ready 后再启动 PM09 C22-F01；如果 C22-F02 的真实 provider 仍不可构造，PM09 必须报告该 direct dependency，而不是提交 no-op production polling。
- C22-F01 provider Ready 后，回到 PM00 实现 C00-F05。真实 command/config/SPA filesystem closure仍是后续独立切片，未闭合前不得声称 user-accessible REST。

## Reference 动作

无。仓库合同、active edges 和真实 Go code 足以裁决；不读取或新增 Reference checkout。

## 真实阻塞

- C00-F05 当前被 C00-F04 与 real C22-F01 provider 双重阻塞。
- user-accessible REST 还被 C00-F01/config、command、built `web/dist` concrete SPA handler、HTTP server adapter/lifecycle integration 阻塞。
- C22-F01 的 production wiring 继续受真实 C22-F02 provider 及其 direct dependencies约束；这不是 PM00 可吞并的范围。

## Catalog 处理

只修正 active catalog 的当前可执行 input/output/test wording；Function IDs、points、ownership、direct edges 与 immutable source planning 不变。active/source totals 不因本次 review 改变。
