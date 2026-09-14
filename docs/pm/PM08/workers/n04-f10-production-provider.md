# N04-F10 — GetXrayBootID production provider

任务：纠正并闭合 N04-F10 production provider，使 PM10/N05-F01 无需自行发现 Xray 进程即可调用。

目标：保留现有 pure `GetXrayBootID(pid, starttime) string` formatter；在 PM08 既有 production provider 上新增 context-aware 零业务输入 seam，内部读取固定 `xray.service` 的主 PID 和 `/proc/<pid>/stat` starttime，返回稳定 process-lifetime identity 与真实错误。

包含的 Function IDs：N04-F10。

输入/输出与调用接口：Provider PM08；consumer PM10/N05-F01；调用边 `N05-F01 -> N04-F10`。调用方只传 `context.Context`，provider 返回 `(string, error)`；不得把 PID/starttime discovery 推给 PM10。具体 Go 形态优先复用 `RuntimeStatusProvider`，并保留现有 exported formatter，不删除或替换既有 business API。

主要代码路径：`internal/node/xray`。

允许修改的代码路径：`internal/node/xray/**`。

允许修改的文档路径：本文件与 `docs/pm/PM08/README.md`。

需要保持的错误/日志行为：systemd command、`/proc/<pid>/stat` read 和 parse 失败返回 error；存在底层 cause 时必须保留 `errors.Is` 链，并包含 `module=xray`、`function=GetXrayBootID`、`unit=xray.service` 与准确 phase。无 retry、fallback 或额外 process discovery。

实现细节按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际读适用源码、模板与调用流程，结合现行合同择优并记录来源；已有 provider/合同不构成免读依据。本次不新增外部研究声明。

完成后如何证明行为：最小测试覆盖真实 process identity 读取路径、同一 PID/starttime 稳定、PID/starttime 变化改变 ID，以及 command/read/parse error cause/context；运行 focused test、package race、相关 vet、gofmt、diff check 与严格允许路径检查。全仓测试只在收口时运行一次，并区分 clean baseline 既有失败。

修改链路、调用关系与数据流闭环：`context -> xray.service MainPID -> /proc/<pid>/stat starttime -> existing formatter -> boot ID`；PM10/N05-F01 只消费 provider seam，本任务不写 PM10 caller。

GitHub PM issue / Worker issue：PM tracking #41；Worker Issue #753；唯一产品 branch `pm08/n04-f10-production-provider-753`；交付 PR #754。

允许的临时变通和后续技术债：无。

不在本任务处理：不修改或删除现有 formatter；不实现 PM10/N05-F01、StartSlot、deployment、stats/traffic、counter/policy、Agent wiring、shared schema、重试、fallback 或无需求 validation。

文档整理：本文件保存任务 current 与 fixed-head 证据；Worker 在实现关键节点去重、修正过时 current，并在 Ready handoff 写明实际路径、commit/PR、验证、下游 seam 和遗留。仅发现与本任务直接相关且应归档内容时，精确建议 PM08 更新 archive/index，不默认读取历史。

启动按 [docs/README 唯一链](../../../README.md#唯一启动链)及 [PM/Worker 路由](../../../routes/PM_INDEX.md)执行；按相关性读取本任务与直接依赖。模型、权限、实际 assigned cwd、自有配置认证和 Git/GitHub 生命周期统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)及 [GITHUB](../../../core/GITHUB.md)核验，不沿用旧账号、目录或 Session 指令。

文档冲突：fresh 已确认 active contract 的零输入 service 与现有 formatter 不闭合；本任务按用户最新明确纠正新增 provider seam。若需要删除/替换既有 exported business API、修改 PM10/shared code 或扩大 ownership，立即停止并向 PM08 精确上报作用、原因、影响，由 PM08 报 Supervisor 取得确认。

实现与验证（2026-08-24）：稳定实现 commit `814370d11b12e3f4e95ae09740544ca3d14baa40`，MainPID 校正与新增 parse-cause tests commit `79c5020fd12e4231e860ef5d41f3aa7da30affaa`。新增 `(*RuntimeStatusProvider).GetXrayBootID(ctx)`，精确执行 `systemctl show xray.service --property=MainPID`，拒绝 `MainPID<=0`，读取 `/proc/<pid>/stat` field 22，并复用既有 `GetXrayBootID(pid, starttime)` formatter；未修改 formatter、PM10 caller 或其他 ownership。focused `go test`、稳定/变化 identity `-count=100`、`go test -count=1 ./internal/node/xray`、package race、`go vet ./internal/node/xray`、`go vet ./...`、gofmt、`git diff --check` 与严格 allowlist 均通过。`go test -count=1 ./...` 仅失败于未改动的 `internal/node/ipc/common` `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`；该包相对 baseline 无 diff，归类为既有 root permission-probe 环境失败，不是本任务回归。

错误证明：systemd command 与 `/proc` read 失败保留 `errors.Is` cause，并包含 `module=xray/function=GetXrayBootID/unit=xray.service` 与 `phase=systemd`、`phase=process`； `/proc` stat parse 失败包含 `phase=process-parse`。下游 seam 为 PM10/N05-F01 仅传 `context.Context` 并消费 `(string, error)`；本任务不实现 caller，遗留仅为下游接入。

Closeout（fresh，2026-08-24）：唯一产品 PR [#754](https://github.com/wcyws/xui/pull/754) 的 accepted head 为 `685c99cfd1eae03eb78669ecc0418701a48ef072`，PM fixed-head review 为 Standards `0 hard / 0 smell`、Spec `PASS / 0 blocker`，4 条 review thread 均已 resolved；PR 已以 merge commit `297dc0704fbd317bd296410557c83879b80968ac` 合入 `main`，Issue #753 已按 completed 关闭，tracking #41 保持 OPEN。实际修改路径为 `internal/node/xray/get_xray_boot_id_provider.go`、`internal/node/xray/get_xray_boot_id_provider_test.go`、本文件和 `docs/pm/PM08/README.md`。正式 Worker Session/task `01a032ad-ba82-7340-b962-e0f4529b31e1` 已归档；clean assigned worktree、远端和本地实现分支 `pm08/n04-f10-production-provider-753` 已回收。PM10/N05-F01 可声明 `GetXrayBootID(ctx) (string, error)` seam 并由 provider 完成 PID/starttime discovery；PM10 caller 仍由 PM10 实现，无 workaround 或 PM08 functional technical debt。
