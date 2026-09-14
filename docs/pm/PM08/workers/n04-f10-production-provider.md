# N04-F10 — GetXrayBootID production provider

## 当前接口与调用边界

`(*RuntimeStatusProvider).GetXrayBootID(ctx context.Context) (string, error)` 已实现。它精确执行
`systemctl show xray.service --property=MainPID`，读取 `/proc/<pid>/stat` 的 field 22 starttime，再调用
[纯 formatter](n04-f10-get-xray-boot-id.md) `GetXrayBootID(pid, starttime)` 生成 process-lifetime identity。
PM10/N05-F01 的规划输入只有 context；发现 PID/starttime 已由 provider 闭合，不是 caller 的待办。
N05-F01 采集编排与 production Agent 接线仍未实现。

实现文件为 `internal/node/xray/get_xray_boot_id_provider.go`。MainPID<=0、命令、读取和解析失败均返回真实
error；底层 cause 可追溯，并保留 module=xray、function=GetXrayBootID、unit=xray.service 和准确 phase。
没有 retry、fallback 或额外发现机制，不修改 pure formatter、policy 或 counter。

[Issue #753](https://github.com/wcyws/xui/issues/753) / [PR #754](https://github.com/wcyws/xui/pull/754)
已交付；当前状态与文档任务见 [PM README](../README.md)。下面是固定版本的原验证记录，本轮未重跑产品测试。

## 固定版本证据

实现与验证（2026-08-24）：稳定实现 commit `814370d11b12e3f4e95ae09740544ca3d14baa40`，MainPID 校正与新增 parse-cause tests commit `79c5020fd12e4231e860ef5d41f3aa7da30affaa`。新增 `(*RuntimeStatusProvider).GetXrayBootID(ctx)`，精确执行 `systemctl show xray.service --property=MainPID`，拒绝 `MainPID<=0`，读取 `/proc/<pid>/stat` field 22，并复用既有 `GetXrayBootID(pid, starttime)` formatter；未修改 formatter、PM10 caller 或其他 ownership。focused `go test`、稳定/变化 identity `-count=100`、`go test -count=1 ./internal/node/xray`、package race、`go vet ./internal/node/xray`、`go vet ./...`、gofmt、`git diff --check` 与严格 allowlist 均通过。`go test -count=1 ./...` 仅失败于未改动的 `internal/node/ipc/common` `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`；该包相对 baseline 无 diff，归类为既有 root permission-probe 环境失败，不是本任务回归。

错误证明：systemd command 与 `/proc` read 失败保留 `errors.Is` cause，并包含 `module=xray/function=GetXrayBootID/unit=xray.service` 与 `phase=systemd`、`phase=process`； `/proc` stat parse 失败包含 `phase=process-parse`。下游 seam 为 PM10/N05-F01 仅传 `context.Context` 并消费 `(string, error)`；本任务不实现 caller，遗留仅为下游接入。

Closeout（2026-08-24 交付记录）：唯一产品 PR [#754](https://github.com/wcyws/xui/pull/754) 的 accepted head 为 `685c99cfd1eae03eb78669ecc0418701a48ef072`，PM fixed-head review 为 Standards `0 hard / 0 smell`、Spec `PASS / 0 blocker`，4 条 review thread 均已 resolved；PR 已以 merge commit `297dc0704fbd317bd296410557c83879b80968ac` 合入 `main`，Issue #753 已按 completed 关闭，tracking #41 保持 OPEN。实际修改路径为 `internal/node/xray/get_xray_boot_id_provider.go`、`internal/node/xray/get_xray_boot_id_provider_test.go`、本文件和 `docs/pm/PM08/README.md`。正式 Worker Session/task `01a032ad-ba82-7340-b962-e0f4529b31e1` 已归档；clean assigned worktree、远端和本地实现分支 `pm08/n04-f10-production-provider-753` 已回收。PM10/N05-F01 可声明 `GetXrayBootID(ctx) (string, error)` seam 并由 provider 完成 PID/starttime discovery；PM10 caller 仍由 PM10 实现，无 workaround 或 PM08 functional technical debt。
