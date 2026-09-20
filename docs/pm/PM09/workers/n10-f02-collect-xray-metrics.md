# N10-F02 CollectXrayMetrics

## 任务与唯一链

PM09 tracking [#805](https://github.com/wcyws/xui/issues/805)，Function [#1365](https://github.com/wcyws/xui/issues/1365)，协调 #1363。唯一分支 `codex/pm09-n10-f02-collect-xray-metrics-1365`，基线 `a6134534480158d17871bbc0a703697f792ea774`，一个 PR。PM `01a0beca-bf1e-7193-af8d-5873d130d547`，assigned39f5。正式 Worker ID `01a0bece-2f47-7762-a898-382b6886673e`，实际为 `gpt-5.6-luna/max`、assigned cwd `a45d`、`danger-full-access/never`；`capi` 自有 HOME/CODEX_HOME，`gh`/sudo 已实核（`sudo -n -l` 为 `(ALL : ALL) ALL` 与 `(ALL) NOPASSWD: ALL`，`sudo -n id` 为 uid=0 root）。Worker 已在既有远端分支接管，未新建工作树。

所有恢复从实际 assigned cwd 的 `docs/README.md` → USER_REQUIREMENTS → USER_DIALOGUE 专题索引 → archive/README 索引 → 本 Worker task → fresh Role/Git/GitHub/代码。Role/模型/权限/生命周期按 DELIVERY，GitHub 按 GITHUB。不得换到其他人的目录编辑或自行另建工作树。

## 冻结最小合同

- 新增 `NewXrayMetricsCollector().CollectXrayMetrics(ctx)`，生产构造器直接绑定已有 `xray.NewRuntimeStatusProvider()`，单次调用 N04-F05 `GetRuntimeStatus(ctx)`，不修改其类型或运行/启动/重启职责。
- 返回 typed `XrayMetrics`：runtime 原始 PID/RSSBytes/StartedAt/ExitStatus；version；automatic restart count；listeners。各段可缺失并报告具体失败原因；有失败时保留独立成功段与底层 cause，不能空成功或填零。具体最小 Go DTO/错误承载由 Worker 按现有风格实现并记录。
- 活进程版本来自该 PID 的 `/proc/<pid>/exe version`；采用官方命令，解析真实 Xray version token，拒绝 unknown 占位。PID0 为已有 provider 的合法 inactive 状态；没有运行进程时版本/监听明确不可用，不查猜测安装路径。
- restart 是 `systemctl show xray.service --property=NRestarts` 的 unsigned 自动重启计数。它不是 lifetime 或手动重启总次数：服务停止后下次非自动 start、reset-failed 等可重置；collector 不重置或累计。
- listeners 只包含该 PID 拥有的本机 IPv4/IPv6 TCP LISTEN、未连接且绑定本地端口的 UDP socket，输出协议/地址/端口；不等于期望配置端口、公网可达或业务 ready。不包含 TCP established、连接式 UDP、其他进程 socket。不读取配置猜测端口。无 socket 是正常空列表；进程/权限/读取失败不是空列表。
- 近邻只读观察，不保证跨来源原子时刻；不增加 cache/EMA/daemon/retry/public probe/系统修改。F06 外层 duration/error/readiness、IPC/SSH/polling/生产 Agent composition、PM12/cert、PM10/traffic/B账本/资格和完整 Push 均范围外。

实际 DTO 为 `XrayMetrics`：`Runtime *XrayRuntimeMetrics`、`Version *string`、`AutomaticRestartCount *uint64`、`Listeners *[]XrayListener` 和 `Unavailable map[string]string`。runtime 保留 `PID/RSSBytes/StartedAt/ExitStatus`；listener 保留 `Protocol/Address/Port`。成功但无 socket 返回非 nil 空 listeners；段失败只写对应 `runtime`、`version`、`automatic_restart_count` 或 `listeners` cause，cause 文本保留底层错误和读取阶段。runtime 失败时 version/listeners 依赖段各自标为不可用，但 restart count 仍独立读取；PID0 保留 inactive runtime，并将 version/listeners 标为 `MainPID=0`，不访问 `/proc/0`。listeners 读取 `/proc/<runtime PID>/fd` inode 与同一 PID 的 `/proc/<runtime PID>/net/{tcp,tcp6,udp,udp6}`；UDP 额外要求 remote 为全零且 local port 大于 0。

## Allowlist 与文档责任

Worker 只写 `internal/node/metrics` 内本次 Core metrics 新文件和必要最小测试，以及本 task。`go.mod/go.sum` 仅必要新直接依赖最小增量、不得升级旧依赖；预计无需新增。F01/F03/F04 代码与行为不变。不得改 PM08 runtime、任何 shared type/calls 或别的 Function。

PM 唯一集成 `docs/pm/PM09/README.md` 和两 catalog 中 N10-F02 input/output/state_contract；Worker 不改这些文件。各 Role 维护自有 current/证据，按相关性清理过时内容/维护索引；Worker 的跨 owner 文档或关键产品冲突报 PM，PM 再报 Supervisor，不自行扩大。不得删除未授权业务代码/fallback。

## 实际 Reference 与采用理由

- `MHSanaei/3x-ui` `2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/web/service/server.go:627-695` 和 `internal/xray/process.go:541-583`。采用实际进程/执行版本命令的思路；拒绝内嵌 process owner、缓存、Unknown/0 成功占位及历史时间序列。
- `XTLS/Xray-core` v26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`main/version.go` 的 `version` 命令与 core.VersionStatement；Worker 实读其调用源码及真实官方 release。不编译/修改 Core。官方 binary `/tmp/xui-pm06-c17-f02/core/xray` 输出首行 `Xray 26.7.28 ... 5ca6f4b`，SHA256 为 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；collector 只取首个 `Xray` 行的第二 token，拒绝 `unknown`，不额外发明 semver 约束。
- `systemd/systemd` v255 `db11bab38ccf1ed257f310d29070843d4c58ea01`：`src/core/dbus-service.c` NRestarts 导出 n_restarts；`src/core/service.c` 自动重启递增、非自动 start flush、reset-failed 清零。采用原始只读值，不建立第二份历史计数。
- gopsutil 已有 v4.26.8：实际 `/home/capi/go/pkg/mod/github.com/shirou/gopsutil/v4@v4.26.8/net/net_linux.go` 中 `ConnectionsPid...` 在 fd error 且 empty map 时会返回空成功、`getProcInodes` 还忽略 Readlink error。为保持真实失败采用直接 proc socket/inode 读取的最小 Linux 实现；不复制其宽泛跨平台框架，不以“已有库”掩盖失败。

## 必要阅读与历史

读 PM08 README、`runtime_status.go` 与 [N04-F05 task](../../PM08/workers/n04-f05-get-runtime-status.md)，PM09 README 和 F01/F03/F04 实际接口，PRODUCT/ARCHITECTURE 的 Core/遥测/真实错误，catalog N10-F02/N04-F05 及直接调用边。历史仅 #1356 最终回执和 `docs/archive/2026-09-20_USER_TELEMETRY_CONSUMPTION_TAKEOVER.md` F01/F04 边界。旧角色均已结束，不恢复。保全 c002/锁、六 refs/pm17-preserve、旧 stack 分支和 `/tmp/xui-pm17-f21-preservation/old-stack.bundle`。

## Worker 实现与验证（2026-09-20）

- 仅新增 `internal/node/metrics/xray_metrics.go` 与 `internal/node/metrics/xray_metrics_test.go`；未改 `go.mod/go.sum`、PM08/F01/F03/F04、PM09 README 或 catalog。生产构造器直接复用 N04-F05 `xray.NewRuntimeStatusProvider()`；命令读取、PID-specific proc fd/net、失败保留和排序均在本次 Core collector 内完成。
- `/usr/local/go/bin/gofmt -w internal/node/metrics/xray_metrics.go internal/node/metrics/xray_metrics_test.go` 与 `git diff --check` 通过。
- `/usr/local/go/bin/go test -mod=readonly ./internal/node/metrics -run 'TestXrayMetrics' -count=1 -v` 通过：4 个 fake-provider 分段/partial/inactive 测试通过；无环境变量时真实集成测试按设计 skip。
- `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray /usr/local/go/bin/go test -mod=readonly ./internal/node/metrics -run '^TestXrayMetricsCollectorAgainstPinnedXray$' -count=1 -v` 通过。该测试启动上述真实官方 Core loopback fixture，实际读取 N04-F05 PID/RSS、`/proc/<pid>/exe version`、同 PID fd/net TCP/UDP，并排除当前测试进程控制 socket；systemctl 仅为 protocol fixture，不是 systemd 服务验收。
- `XUI_EXPECT_SYSTEMD_UNAVAILABLE=1 /usr/local/go/bin/go test -mod=readonly ./internal/node/metrics -run '^TestXrayMetricsCollectorReportsRealSystemdFailure$' -count=1 -v` 通过。当前 PID1 是 `supervisord`；未注入时生产 `systemctl` 真实失败被保留为 runtime 与 `NRestarts` 的独立 cause，未宣称真实 systemd 服务部署通过。
- 证据边界：测试 fixture 仅 loopback 且自动清理；未改系统服务、未探测公网。collector 不提供跨段原子快照、readiness、配置端口推断、完整 Push 或 F06 外层错误/时延。
- 正式实现提交为 `8bd47787daaa8d70763412f486b22f84c72188fe`；唯一 PR [#1366](https://github.com/wcyws/xui/pull/1366) 已创建并保持 OPEN，Worker收尾提交为 `1a5120263dd2a5e708efd71cbd9aa22a1ca71cc7`，仅补task证据，产品树不变。

## 最小验证与证据边界

证明生产 N04-F05 调用和真实官方 Xray PID/RSS/version/TCP/UDP 来源及排除其他进程 socket；正常 inactive、真实失败和独立成功保留，底层 cause 可追踪。不仅 fake provider。当前容器 PID1=supervisord（systemd CLI 255），因此可用明确标注的 systemctl protocol fixture 连接真实 N04-F05/proc/Core，并另测未注入时真实 systemd 不可用。不得声称完成真实 systemd 服务部署验收，不改系统服务。测试可启动临时官方 Core/loopback fixture 并自行清理，不探测公网。

记录最小命令、实际值、来源对照与限制；不运行全仓 go test/lint/无关矩阵。Worker 提交并 push 原分支、创建唯一 PR 关联 #1365/#805，返回 fixed head、路径、验证、真实 Role/权限/cwd 后自然结束，待 PM 独立验收；同一 PR 返修。PM 完成合并/Worker自然终态归档回核和精确干净工作树/分支回收，PM保持可见交Supervisor归档。

Worker 不读取、管理或等待 Zcode。PM intake 已完整读协议及 #287/#288/#289/#292：none（本片主线必需provider，无新manifest ID/新Dashboard Nodes Task DTO/PM16资产brief/formatter）。

## PM 独立验收与交接

实现 fixed head `8bd47787daaa8d70763412f486b22f84c72188fe` 在 PM assigned39f5 独立验收通过，[原PR验收记录及可复现补充测试](https://github.com/wcyws/xui/pull/1366#issuecomment-5749958549)。`XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray XUI_EXPECT_SYSTEMD_UNAVAILABLE=1 /usr/local/go/bin/go test -mod=readonly ./internal/node/metrics -run TestXrayMetrics -count=1 -v`：6 PASS、0.060s、无SKIP。生产构造器/N04-F05/实际exe/proc链和失败语义已逐行核对；PM初读发现的collector自身netns路径、未绑定UDP两项已在同一实现修正，未改其他Function。

一次临时Go overlay额外证正常socket-free活子进程返回非nil空列表、真实fd/net ENOTDIR失败保留nil与准确path/cause；2 PASS、0.063s，未修改产品文件。真实Core样本PID1449245、RSS33517568 bytes、version26.7.28、TCP127.0.0.1:37525、UDP127.0.0.1:58521，控制进程socket排除。StartedAt与NRestarts=3是明确systemctl协议fixture值，不是活systemd证据。官方zip SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40` 与GitHub release digest一致，binary与其zip entry校验一致。

实际runtime/systemctl失败含phase=systemd及exit status 1，NRestarts独立失败同样保留；cause为文本，不保留可供errors.Is的error对象。IPv6地址映射由fixture验证，本轮live Core为IPv4。当前容器不证明真实systemd服务成功、自动重启生命周期或业务ready；不把测试fixture的重启数/时间当产品观察。F06/IPC/SSH/polling/生产Agent/中心水位资格与完整Push仍独立。

用户额度中断后明确“原班人马”恢复；同一PM/Worker/Issue/branch/PR继续，无替代Role或额外额度探测。Worker最新turn `01a0bee5-6a31-7741-98bf-ed4602ec7cd7` 已自然completed/error=null，assigneda45d clean/detached，最终包已交PM。PM已接管原分支，README领域索引与两catalog仅N10-F02 input/output/state字段同步；原PR合并与Worker归档/精确回收最终事实写#805。PM保持visible，assigned clean/detached后交Supervisor归档，不自行下一Function。
