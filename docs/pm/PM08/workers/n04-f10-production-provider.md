# N04-F10 — GetXrayBootID production provider

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：纠正并闭合 N04-F10 production provider，使 PM10/N05-F01 无需自行发现 Xray 进程即可调用。

目标：保留现有 pure `GetXrayBootID(pid, starttime) string` formatter；在 PM08 既有 production provider 上新增 context-aware 零业务输入 seam，内部读取固定 `xray.service` 的主 PID 和 `/proc/<pid>/stat` starttime，返回稳定 process-lifetime identity 与真实错误。

包含的 Function IDs：N04-F10。

输入/输出与调用接口：Provider PM08；consumer PM10/N05-F01；调用边 `N05-F01 -> N04-F10`。调用方只传 `context.Context`，provider 返回 `(string, error)`；不得把 PID/starttime discovery 推给 PM10。具体 Go 形态优先复用 `RuntimeStatusProvider`，并保留现有 exported formatter，不删除或替换既有 business API。

主要代码路径：`internal/node/xray`。

允许修改的代码路径：`internal/node/xray/**`。

允许修改的文档路径：本文件与 `docs/pm/PM08/README.md`。

需要保持的错误/日志行为：systemd command、`/proc/<pid>/stat` read 和 parse 失败返回 error；存在底层 cause 时必须保留 `errors.Is` 链，并包含 `module=xray`、`function=GetXrayBootID`、`unit=xray.service` 与准确 phase。无 retry、fallback 或额外 process discovery。

Reference 文件：无。Linux `/proc/<pid>/stat` field 22 和 systemd `MainPID` 已由 current 合同指定；如实现中发现会改变产品行为的事实缺口，停止并上报 PM08，不自行扩展 Reference 或产品合同。

完成后如何证明行为：最小测试覆盖真实 process identity 读取路径、同一 PID/starttime 稳定、PID/starttime 变化改变 ID，以及 command/read/parse error cause/context；运行 focused test、package race、相关 vet、gofmt、diff check 与严格允许路径检查。全仓测试只在收口时运行一次，并区分 clean baseline 既有失败。

修改链路、调用关系与数据流闭环：`context -> xray.service MainPID -> /proc/<pid>/stat starttime -> existing formatter -> boot ID`；PM10/N05-F01 只消费 provider seam，本任务不写 PM10 caller。

GitHub PM issue / Worker issue：PM tracking #41；Worker Issue #753；唯一产品 branch `pm08/n04-f10-production-provider-753`；PR 待 Worker 创建且只能有一个。

允许的临时变通和后续技术债：无。

不在本任务处理：不修改或删除现有 formatter；不实现 PM10/N05-F01、StartSlot、deployment、stats/traffic、counter/policy、Agent wiring、shared schema、重试、fallback 或无需求 validation。

文档整理：本文件保存任务 current 与 fixed-head 证据；Worker 在实现关键节点去重、修正过时 current，并在 Ready handoff 写明实际路径、commit/PR、验证、下游 seam 和遗留。仅发现与本任务直接相关且应归档内容时，精确建议 PM08 更新 archive/index，不默认读取历史。

上下文规则：严格遵守 `docs/README.md` 唯一启动链；按 Worker route 读取本文件、目标代码、Issue #753/PR、active N04-F10/N05-F01 catalog/call edges，并 fresh 核验 assigned cwd/worktree、Session/Role、Git/GitHub 和依赖。需要展开的历史对象仅 #711/#712 与既有 `docs/pm/PM08/workers/n04-f10-get-xray-boot-id.md`，只作原 formatter 线索；source/archive/旧状态不得覆盖 fresh 事实。Worker 不读取、恢复、管理或等待 Zcode，候选只报 PM。

环境与权限：正式 Worker 必须使用 Codex 创建流程实际分配的独立 cwd/worktree；不得 `cd` 或切换共享 `/work/xui` 到产品分支。共享 `/work/xui` 仅允许 fresh 只读核验 main，除非它恰是 assigned cwd。项目 Role 不绑定 Linux 用户名；保留当前 Linux 用户自己的 HOME、Codex HOME、配置、认证和 token，具备完全访问与 root 级权限能力，不混用其他用户环境，不记录 secret。

文档冲突：fresh 已确认 active contract 的零输入 service 与现有 formatter 不闭合；本任务按用户最新明确纠正新增 provider seam。若需要删除/替换既有 exported business API、修改 PM10/shared code 或扩大 ownership，立即停止并向 PM08 精确上报作用、原因、影响，由 PM08 报 Supervisor 取得确认。

启动验收（fresh，2026-08-24）：正式 Worker Session/task 为 `01a032ad-ba82-7340-b962-e0f4529b31e1`，Role 为 Worker，实际模型/reasoning 为 `gpt-5.6-luna` / `max`。当前 Linux 用户为 `root`，使用自己的 `HOME=/root`、`CODEX_HOME=/root/.codex`；`/root/.codex/config.toml` 与 `/root/.codex/auth.json` 均存在，仅核验存在性，未记录任何 secret/token。filesystem 为 unrestricted、sandbox disabled、approval `never`，当前用户 UID 0，具备完全访问与 root 级权限能力。

assigned cwd/worktree 为 `/root/.codex/worktrees/c406/xui`；fresh 复验为 clean，branch/upstream 为 `pm08/n04-f10-production-provider-753` / `origin/pm08/n04-f10-production-provider-753`，两者均指向 startup head `86c2ef043bf7811c82050419c57259b91ec9e7e8`，且该 branch 未被其他 worktree 占用。baseline 为 `origin/main@9438bca4fe1a1e86beed57c65771662d9e302fce`；唯一 remote 为 `origin`。此前 detached gate 已由 PM08 在同一 assigned worktree attach 到既有唯一 branch，未创建替代对象。

实现与验证（2026-08-24）：稳定实现 commit `814370d11b12e3f4e95ae09740544ca3d14baa40`，MainPID 校正与新增 parse-cause tests commit `79c5020fd12e4231e860ef5d41f3aa7da30affaa`。新增 `(*RuntimeStatusProvider).GetXrayBootID(ctx)`，精确执行 `systemctl show xray.service --property=MainPID`，拒绝 `MainPID<=0`，读取 `/proc/<pid>/stat` field 22，并复用既有 `GetXrayBootID(pid, starttime)` formatter；未修改 formatter、PM10 caller 或其他 ownership。focused `go test`、稳定/变化 identity `-count=100`、`go test -count=1 ./internal/node/xray`、package race、`go vet ./internal/node/xray`、`go vet ./...`、gofmt、`git diff --check` 与严格 allowlist 均通过。`go test -count=1 ./...` 仅失败于未改动的 `internal/node/ipc/common` `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`；该包相对 baseline 无 diff，归类为既有 root permission-probe 环境失败，不是本任务回归。

错误证明：systemd command 与 `/proc` read 失败保留 `errors.Is` cause，并包含 `module=xray/function=GetXrayBootID/unit=xray.service` 与 `phase=systemd`、`phase=process`； `/proc` stat parse 失败包含 `phase=process-parse`。下游 seam 为 PM10/N05-F01 仅传 `context.Context` 并消费 `(string, error)`；本任务不实现 caller，遗留仅为下游接入。

Closeout（fresh，2026-08-24）：唯一产品 PR [#754](https://github.com/wcyws/xui/pull/754) 的 accepted head 为 `685c99cfd1eae03eb78669ecc0418701a48ef072`，PM fixed-head review 为 Standards `0 hard / 0 smell`、Spec `PASS / 0 blocker`，4 条 review thread 均已 resolved；PR 已以 merge commit `297dc0704fbd317bd296410557c83879b80968ac` 合入 `main`，Issue #753 已按 completed 关闭，tracking #41 保持 OPEN。实际修改路径为 `internal/node/xray/get_xray_boot_id_provider.go`、`internal/node/xray/get_xray_boot_id_provider_test.go`、本文件和 `docs/pm/PM08/README.md`。正式 Worker Session/task `01a032ad-ba82-7340-b962-e0f4529b31e1` 已归档；clean assigned worktree `/root/.codex/worktrees/c406/xui`、远端和本地实现分支 `pm08/n04-f10-production-provider-753` 已回收。PM10/N05-F01 可声明 `GetXrayBootID(ctx) (string, error)` seam 并由 provider 完成 PID/starttime discovery；PM10 caller 仍由 PM10 实现，无 workaround 或 PM08 functional technical debt。
