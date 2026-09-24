# N10-F01 — CollectSystemMetrics

PM09 唯一任务；[Function #1360](https://github.com/wcyws/xui/issues/1360)、[tracking #805](https://github.com/wcyws/xui/issues/805)、协调 #1356。基线 `4ca131a09c02cea59fcca84132a9b76f2fd4e0de`，唯一分支 `codex/pm09-n10-f01-collect-system-metrics-1360`；[唯一 PR #1361](https://github.com/wcyws/xui/pull/1361) 已完成 PM 固定 head 独立验收，合并与生命周期最终事实见 #805。PM Session `01a0beac-4d56-7162-a6b3-83aaed762b70`。

## 唯一启动链及责任

实际 assigned cwd 的 docs/README.md → docs/user/USER_REQUIREMENTS.md → docs/user/USER_DIALOGUE.md 索引 → docs/archive/README.md 索引 → 本 Worker task/current → fresh Session/Git/GitHub/catalog/实际代码。读 docs/core/DELIVERY.md、GITHUB.md。Worker 仅展开本片 Reference 与现有 metrics 两个 collector 接口；F04 最终历史证据 #805 issuecomment-5749632046 按需，不通读旧 task/全部 catalog。旧 Supervisor 冻结只属前轮，本轮用户已授权开发。

正式 Worker：独立原生可见可恢复 Session，模型与reasoning按[DELIVERY当前矩阵](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never；使用当前 Linux 用户自己的 HOME/CODEX_HOME/gh 认证与 sudo 能力，启动现场记录实际模型/权限/cwd/基线。不借用他人环境、不另建替代 workspace、不编辑共享 /work/xui。继续原任务时由PM核当前配置；不重复新建。Worker → PM → Supervisor 冲突链；普通实现技术自主解决，越界先报 PM。Worker 不读取/管理/等待 Zcode。

Worker 维护本 task current、实现/验证/Reference 证据及唯一 Issue/PR，阶段性清理失效 current，保留有效来源；需要领域/全局 route/index/历史迁移时给 PM 精确位置，不扩大允许路径。PM 管 README/tracking/catalog、独立验收/原任务返修/原 PR 合并/归档回核和分支目录回收。Worker 完成提交推送、PR 后自然最终返回并停止修改；不自行合并、归档、回收或开启下一 Function。

## 冻结接口与口径

`CollectSystemMetrics() SystemMetrics`，无参数、无下游 provider 前置。SystemMetrics 含八个独立 nullable 段 CPU/Load/Memory/Swap/Disk/Network/Uptime/Kernel，及 `Unavailable map[string]string`，key 为对应小写段名、value 保留读取错误原因。失败段 nil，成功段非 nil（包括真实 0）；成功无 unavailable 条目。无顶层错误短路。具体 Go 类型名/JSON snake_case 可按最简清晰风格落地，不引入泛型 wrapper。N10-F06 是未来 consumer，本片不实现外层。

- CPU：`usage_percent` 0–100，`sample_interval_ms=100` 表示请求窗口；gopsutil `cpu.Percent(100*time.Millisecond,false)` 在本次调用读两次 aggregate /proc/stat；排除 idle/iowait、guest 不重复计算。调度使实际时间至少请求窗口，并非精确每 100ms；不使用 interval=0 的跨调用缓存，不加 EMA/历史/后台。空结果不可当 0。
- Load：`load1/load5/load15`，1/5/15 分钟内核 load，非百分比，不除 CPU 数；Linux sysinfo Loads / 65536。
- Memory：`total_bytes/available_bytes/used_bytes`；gopsutil VirtualMemory，Used=Total-Available；当前 Linux MemAvailable 可复核，底层成熟库自身旧内核口径如实记录，不自建 fallback。
- Swap：`total_bytes/free_bytes/used_bytes`；Linux sysinfo Totalswap/Freeswap × Unit，Used=Total-Free；总量 0 是成功无 swap。
- Disk：`path="/"`、`total_bytes/free_bytes/used_bytes`；gopsutil disk.Usage `/`，Free 是 Bavail，Used=(Blocks-Bfree)×block size，因此保留块使 Total 不保证等于 Used+Free。不枚举 mount/设备，不采 IOPS。
- Network：系统全部接口逐项 `name/received_bytes/sent_bytes`，含 loopback/virtual；gopsutil net.IOCounters(true) /proc/net/dev；不合计避免重复，不猜物理网卡，不算速率；counter 生命周期属于内核接口，不是 Core 流量或用户账本。成功空列表须区别 nil 失败。
- Uptime：`seconds` Linux sysinfo 秒。
- Kernel：`release` Linux uname Release。

Linux load/swap/uptime 可共享一次 sysinfo 读取，失败只标这三个依赖段 unavailable；kernel 独立 Uname。系统各段为顺序近邻观察，非原子统一时刻；无需新增时间/配置/抽象框架。必要私有测试注入只为失败传播/单位映射，不作为公开可配置 provider。

## Reference 与依赖决策

实际阅读 MHSanaei/3x-ui 固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/server.go` Status 67–142、GetStatus 462–605、CPU 约730–810；本机只读副本 `/tmp/xui-system-metrics-reference-server.go`，raw/API 可直接读。其 go.mod 使用 gopsutil/v4 v4.26.8。

已下载/查读 gopsutil/v4 `v4.26.8`，exact `7d254a02800683e5a322b09e1843d3399f66f307`：cpu/cpu.go（正 interval 本次两次样本、busy 除 idle/iowait）、cpu/cpu_linux.go（/proc/stat）；mem/mem_linux.go（MemAvailable、单位、swap 的额外 vmstat 依赖）；disk/disk_unix.go（Statfs、Bavail/Bfree）；net/net_linux.go（逐接口）；load/load_linux.go（文件失败 fallback sysinfo）；host/host_linux.go（sysinfo uptime/Uname release）。采用 CPU/memory/root disk/network 成熟解析，避免手造通用 parser；load/swap/uptime 直接已存在 x/sys/unix 的 Sysinfo，避免 load 库 fallback 与无需求 swap IO counters，kernel 同用 Uname。Reference CPU 缓存/EMA/首读0、虚拟网卡启发式排除、速率历史、公网探测/后台刷新/失败仅日志零值不采用。

允许新增 gopsutil/v4@v4.26.8 直接依赖及本片必需的传递依赖，保持 go 指令与已有依赖版本，记录准确依赖变化；不升级无关库。x/sys 已有。不因依赖名多手造复杂 parser。

## 精确 allowlist

Worker 产品：新增 `internal/node/metrics/system_metrics.go`、`system_metrics_linux.go`（Linux sysinfo/Uname 分离需要时）、`system_metrics_test.go`；小型 fixture 如必要仅 `internal/node/metrics/testdata/system_metrics/**`。依赖仅 `go.mod/go.sum` 上述新增范围。Worker 文档仅本 task。

PM 文档额外仅 `docs/pm/PM09/README.md`。PM 唯一 catalog 集成权仅 `docs/catalog/FUNCTION_CONTRACTS.md` N10-F01 Input/Output/State 三字段及 `docs/catalog/active_function_ownership.csv` 同行同字段；owner/Calls/Caller/ID/points/paths/其他 Function 均不改。

禁止改旧 metrics 文件、TrafficContributionSnapshot/readiness/F04、其他 node/Controller/shared contract/state/schema/migration/composition。无 IPC/SSH/polling/Agent composition/UI、daemon/timer、持久 cache/历史聚合、网络探测、重试/备用流程、泛型框架或第二 truth source。本机只读，不改系统运行状态。业务删除必须报作用/原因/影响后取得用户批准；本任务无删除需求。保全 c002目录/锁、六 refs/pm17-preserve、旧 branches 与 /tmp/xui-pm17-f21-preservation/old-stack.bundle，不广泛 prune 或旧 stack merge/rebase/delete。

## 最小完成证据

真实当前 Linux `CollectSystemMetrics` 全八段可复查值/来源；关键单位与网络范围/CPU interval 的最少确定性断言；至少一个实际本地文件读取失败→失败段 nil+unavailable 原因、其他成功段保留（可用 gopsutil HOST_PROC 的测试隔离环境，不能变成生产配置）。不穷举矩阵。PM 在固定 head 自己运行本片测试/真实来源对照；仅 `go test ./internal/node/metrics -run TestSystemMetrics -count=1 -v` 等本片命名目标，不全仓test/lint/coverage，不运行F04/Core replay。gofmt、diff-check、allowlist 自查。

修改链：本机真实 OS provider → 独立段值/失败 → SystemMetrics；未来外层消费者未接。没有假 provider/no-op 产品完成、债或临时变通。Worker 完成时补 exact commit/PR、实际路径/依赖、命令结果、样例值、来源与尚未闭合外层边界。

## Worker 交付与环境证据（2026-09-20）

- Fresh 实际环境：cwd `/home/capi/.codex/worktrees/a8ba/xui`，Linux 用户 `capi`；已从 App detached HEAD 切回唯一分支，启动基线为 task commit `9a6a50383a17717ab9ef59a0bb0f5af4530dd6bb`，启动时与远端同名分支一致；产品基线 `origin/main=4ca131a09c02cea59fcca84132a9b76f2fd4e0de`。未编辑共享 `/work/xui` 或其他保全资源。
- 当前用户环境证据：`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`；`gh auth status --hostname github.com` 显示当前账号 `wcyws` 已登录、active、HTTPS、repo scope；`sudo -n id` 返回 `uid=0(root) gid=0(root) groups=0(root)`。
- 实际新增：`internal/node/metrics/system_metrics.go` 定义 Linux `SystemMetrics` 与八个 nullable typed sections；`system_metrics_linux.go` 依次读取 CPU、一次 `unix.Sysinfo` 的 load/swap/uptime、gopsutil memory/root disk/逐接口 network、一次 `unix.Uname` kernel；`system_metrics_test.go` 覆盖真实八段范围/单位以及 `HOST_PROC` 文件失败后 memory nil + 原因保留、disk/uptime/kernel 保留。
- Worker 复读并采用 Reference：MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `/tmp/xui-system-metrics-reference-server.go` 对应 `internal/web/service/server.go` Status 67–142、GetStatus 462–605、CPU 约 730–810；保留其 gopsutil 选型，不采用缓存/EMA、虚拟接口过滤、速率历史、公网探测、后台刷新或失败归零。Worker 同时实读 gopsutil/v4 `v4.26.8` exact `7d254a02800683e5a322b09e1843d3399f66f307` 的 `cpu/cpu.go`、`cpu/cpu_linux.go`、`mem/mem_linux.go`、`disk/disk_unix.go`、`net/net_linux.go`、`load/load_linux.go`、`host/host_linux.go`；load/swap/uptime 采用本片明确的单次 `x/sys/unix.Sysinfo`，kernel 采用 `unix.Uname`。
- 依赖变更：直接新增 `github.com/shirou/gopsutil/v4 v4.26.8`；Linux CPU 编译链新增间接 `github.com/tklauser/go-sysconf v0.3.16`、`github.com/tklauser/numcpus v0.11.0`；复用既有 `golang.org/x/sys v0.47.0`。未升级无关库，未加入 gopsutil 其他 OS/测试依赖。
- 定向验证（当前 shell 未把 `go` 放入 PATH，使用当前用户缓存的 Go 1.25.0）：`/home/capi/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.0.linux-amd64/bin/go test -mod=readonly ./internal/node/metrics -run TestSystemMetrics -count=1 -v`、gofmt 与 `git diff --check` 均 PASS。一次真实输出：`cpu=0.84% load=(0.96,0.90,0.69) memory=(6343622656/10148290560/16491913216 bytes) swap=(379072512/6063370240/6442442752 bytes) disk=(14563618816/952508805120/967089201152 bytes) network_interfaces=3 uptime=787178s kernel=6.18.15`；失败证明保留 `memory="couldn't read .../missing-proc/meminfo: ... no such file or directory"`，同时 disk/uptime/kernel 非 nil。该样例是单次当前 Linux 观测，不代表固定值。
- 交付证据：实现与首轮 task/环境/验证记录提交为 `59f5d6a29dc426240af8d62bfab1bc09a5050bf3`，已推送唯一分支 `codex/pm09-n10-f01-collect-system-metrics-1360`；唯一产品 PR [#1361](https://github.com/wcyws/xui/pull/1361)，正文关联 `Closes #1360`、tracking `#805`、协调 `#1356`。N10-F06 外层组合、IPC/SSH、polling、Agent composition、readiness 与其他 collector 仍由后继 Function/PM 负责；PM 独立验收与生命周期见下方及 #805。Worker 不修改 PM README、catalog 或其他 Function 文件。

## PM 固定 head 独立验收

- Fixed head / Worker final：`d8589dbb41bb422b94a9aab9d17491e73110aa06`；实现提交 `59f5d6a29dc426240af8d62bfab1bc09a5050bf3`。PM 在 assigned1c16 checkout 此 head，产品 `internal/node/metrics` tree=`da9b4e144a71ff2a375b8bf1e2eccdb890be5307`；全文复核三个新文件、依赖差异、调用链与分段失败，无产品返修、业务删除或债。
- 实际正式 Worker `01a0beaf-5c0c-70f1-8098-691fbd544c1a`，assigneda8ba，PM 实读 turn_context 为 Luna/max、danger-full-access/never；最新 turn `01a0beaf-5d63-7ee1-91e2-a1f8f349b458` 自然 completed/error=null。原生归档/目录分支回收在原 PR 合并后由 PM 完成，最终事实见 #805；PM 自身保持可见。
- `/usr/local/go/bin/go test -mod=readonly ./internal/node/metrics -run TestSystemMetrics -count=1 -v`：2 PASS，0.209s，无 SKIP；真实 eight sections 与 HOST_PROC 文件失败测试通过。失败时 memory=nil，Unavailable 保留具体 missing-proc/meminfo 打开失败，disk/uptime/kernel 非 nil；该读取失败也影响 CPU/network，不把它误称为只损坏 memory 的注入。
- PM 额外一次临时只读 test overlay 调用同一固定产品代码，对照原生来源；未修改产品或加入永久测试矩阵。CPU 调用耗时 `101.634676ms`，usage=`1.6528926777547355%`；memory total=`16491913216`、available=`10157395968`、used=`6334517248` bytes；swap total=`6442442752`、free=`6063353856`、used=`379088896` bytes；disk total=`967089201152`、free=`952508817408`、used=`14563606528` bytes；load=`1.1318359375/0.7080078125/0.64453125`；uptime=`787506s`；kernel=`6.18.15`。
- 来源校验：`/proc/meminfo` MemTotal/SwapTotal ×1024 与结果相等；`statfs /` Blocks=`236105762` × Bsize=`4096` 与 disk total 相等；kernel 对照 `/proc/sys/kernel/osrelease`，uptime 对照 `/proc/uptime`（sysinfo 整秒与文件小数允许秒级差）；`/proc/loadavg=1.13 0.71 0.64` 与 sysinfo 精度相符。动态 available/used/load 是近邻观察，不要求后读数相等。
- 逐网卡原生前后夹验通过：`lo rx/tx=761710133/761710133`，`ztjlh2gtdq=2035976995/16113941373`，`eth0=14655674810/27231451379` bytes；全部 names 与 `/proc/net/dev` 一致，每个值位于调用前后同源 counter 范围内，包括虚拟网卡与 loopback。临时校验命令/源码随 PR 的 PM 验收评论保全，可按 assigned cwd 重放。
- gopsutil CPU Linux Times 对某些读取失败返回空 slice 而非底层 cause；本实现把空 percent 转成明确 `cpu percent returned no samples` unavailable，不冒充 0。Memory errors 保留库错误文本；所有段按现有 provider 精度，不扩监控产品。
- Standards/Spec：仅本片允许文件；新直接依赖 gopsutil v4.26.8、两个 Linux CPU 间接依赖，go 指令与原库版本/校验和均未改；只读 API→真实 OS→typed 段值/Unavailable 闭合；无 cache/daemon/EMA/retry/公网探测，无流量账本含义。gofmt/diff-check PASS。Worker 初始 PR 正文 shell 引号问题已原 PR 修正，不影响产品。
- PM 整理本 task 的启动时态与一条无依据的“成功空列表已测试”措辞，保留实际测试覆盖；README current/索引与两个 catalog 的 N10-F01 input/output/state 精确同步，不改任何其他行或字段。Zcode: none（#287 无新 Reference manifest ID；#288 本片未交付 Dashboard/Nodes/Task DTO 或新增可选 corpus 价值；#289 无 PM16 brief；#292 无 formatter/version；本 collector 是主线必需 provider）。

本片只交付 N10-F01；N10-F06 外层/readiness/error-duration、IPC/SSH/production polling/Agent composition、中心 F11 水位/F12 资格及完整策略/Push/Apply 仍独立未闭合，不能以系统网卡累计代替 Core 贡献或用户 B 账本。最终 Issue/PR/final/merge SHA、归档与回收回核统一见 #805 本片最终包。
