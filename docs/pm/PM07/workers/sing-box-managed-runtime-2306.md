# #2306 · 同节点 sing-box 受管版本的实际观察与恢复

## 用户结果与所有权

当独立受管节点以零业务入站、仅 loopback API 的同一份管理配置运行时，管理员能在原简体中文「节点 → 详情」看到该 Node 当次真正在运行的官方 1.14.4 或 1.14.5、同代实例收发和节点采样 UTC。证明同一 Node、同一配置和现有 sing-box.service 沿原 binder/实际启动 1.14.4 → 1.14.5 → 1.14.4。真实运行与已安装文件、Draft 目标、正式 applied revision 和限额状态各自按原来源显示。实际管理切换由隔离现场执行并注明触发入口，浏览器沿原产品读入口。覆盖 N04-F05 与 C22-F03 的直接观察；C22-F02、原独立管理段与安全详情是生产消费者。依据主管决定 5718，直属和唯一集成验收为 PM07-sing-box-2271；PM08/PM09 分别保持永久运行/观察 ownership。沿 #2271 唯一 draft #2273，Worker 在 PM 分配的一个 detached 树提交，PM 独占 xnode-3 现场和 xnode-1 隔离中心。

## 冻结行为

- Node 以 sing-box.service 实际 active/MainPID 为起点。用同一进程实际完整 argv（精确 canonical 受管安装程序、run -c、原唯一 ConfigPath）、加载 executable 与该受管文件同 inode、对应本机架构和版本的官方 native 摘要、loopback `/version` 与官件版本的一致性及原进程代际校验，确认实际运行的裸版本。管理健康/观察复用同一版本事实；保留现有健康就绪及独立观察语义。整个过程以证据确认 .4/.5，只有安装资格的 .3、musl checker 摘要、错摘要/路径/argv/API 版本/代际都不能确认受管运行。没有以安装状态、草稿目标、固定常量、活动 PID 或单一 HTTP 文本代替实际版本。
- Agent 原 snapshot 与同一个 `sing_box` 及 `sing_box_instance_traffic` 独立段消费结果。原 `/connections` 读取的绝对实例收发及其节点 UTC 严格绑定本次 runtime 样本，同一段前后代际冲突按原错误；无业务流量时真实取得的零及独立真实读取失败语义保留。原节点持久 `running_config`、 账本、策略及 applied 保持其真实来源。
- 正常中心共享 SSH `xnode snapshot --json` → F02/F03 → 原同 Node 持久观察 → 原 `GET /api/v1/nodes/{id}` → 原详情使用两裸版本及对应官件资格。保正 PID/boot、native digest、唯一配置摘要、回环/时间/目标归属值、错误隔离、同代一致性和历史缺段；实例段不存在/失败时原独立运行版本仍可读，存在且版本或 boot 明确冲突沿原结果。HTTP/JSON、现有 DB、stored raw、旧 .4、旧 .3 安装、旧 Xray、中心校验版和引导配对沿原合同。当前前端已读到原 `isBareCoreVersion` 及通用中文渲染，无前端修改需求。
- 正式 Push 的应用/重启、完整 source 恢复与当前 A/最近 B/到期、官方可恢复计量、实际施限及同业务修订代理仍依原责任。隔离用 binder/start/restore 提供真实管理进程事实。产品路径保持原单服务和唯一配置，不引入新入口、独立服务、新配置、额外状态或背景任务。

## 调用、来源与允许路径

基线 `124e0903b4fad6dace44b3415d073c26250550fe` 的真实首差在 `internal/node/singbox/runtime.go` 固定 version/path/arch digest，以及 `internal/controller/telemetry/singbox_runtime.go` 和 `singbox_instance_traffic.go` 的 .4 固定检查。重点直接复用已有 `installedBinaryPath`、原 /proc、摘要和管理请求的观察；`cmd/xnode/core_bootstrap.go` 调用实际 `install.UnitInstaller.BindSingBoxService`、systemctl 与现观察；`internal/node/agent/singbox_management.go` 已接 Probe/Observe/CollectInstanceTraffic；`internal/node/metrics/node_snapshot.go` 已以本次 Runtime 组合；F03 原分段和原 Node 读侧照常消费。当前版本清单原本已有 .4/.5 两架构及 .3 安装，核当前资格及用途差异后在这一清单表达本次受管版本选择。

复用项目 #2165 的现有可信 installed/loaded pair、旧 pair 与真实服务绑定、恢复后 fresh 观察的约束。此次管理配置无业务 input 和已应用修订，项目 #2165 的业务 source 和限制门槛由各自生产流程保留。上游官方 v1.14.4 `c005f35300ce76427dc285481ec5695f5b179cd2`、v1.14.5 `a6844a780ba173e189a018d0ac62df67cd50b8e9` 的 `cmd/sing-box/cmd_run.go`、`experimental/clashapi/server.go` 与 `connections.go` 已经逐文件官方 HTTPS/TLS=0 读回，三文件各自逐字相同。原生启动、版本响应格式和两实例总量直接用上游实现。正式发行标签与两 native archive digests 已按官方 API/现清单核同。

允许实际所需 `internal/node/singbox/{runtime,assets,instance_traffic}.go`，`internal/node/agent/singbox_management.go`，`internal/controller/telemetry/{singbox_runtime,singbox_instance_traffic}.go`，这些文件的直接定向测试。原 `internal/contracts/coreversions` 只允许相应受管版本选择及直接测试。确需复用启动时限 `cmd/xnode/core_bootstrap.go` 原管理运行调用及 `internal/node/install/xray_unit.go` 既有 sing-box binder，保持行为。确遇前端直接首差先报 PM，本题目前确认已有消费者。运行材料在 Worker 树自己的 `.local/`，任务文档可原位澄清。PM 持领域 README/必要 PM08/09 接口和精确 catalog 镜像，Worker 交拟受影响说明。遇到其它直接路径或授权/计量/正式业务界面冲突给具体原件和 owner，当前合法直接工作继续。禁止 Git 及 wrapper 自动维护，fetch --no-auto-maintenance，官方网络访问逐请求核 TLS。

## 最小可验收证据

Worker 用独立本地输入、自有回环端口/临时目录、两个真实核验 native 程序和实际 Agent/CLI 一次完整窗口，给可运行命令、期望/实际、必要原始输出和 exact commit。采用可用的本地服务观察条件；若本地 systemd 观测受到隔离，标明代替的最小边界，保当次实际 /proc、官件和 loopback。覆盖 .4、.5、恢复 .4 三个代际及中心正常生产 parser/SQLite/detail 消费、旧 .4 和一项决定性的版本或代际反证。配置真校验、实际成功读取零与错误各照实保留。优先直接用已有测试/运行材料；无需要时不重跑历史。首次取得真实调用集成或原件首差报 PM。PM 以自己的不同 Node 标识、原独立管理配置和预封预期，在 xnode-3 真 systemd / xnode-1 真 Docker、同中心中文详情上独立亲验，另验进程、配置与节点采样、账本/修订读回，按原现场保全归还。

本任到 exact detached 实现和可运行证明、限定差异与原件交直属 PM。版本资格、恢复流程、共用观察/写入 owner 或上下文可信度变化即提前复核。全文读 PRODUCT「中心保存与节点应用」「两层流量与限制」「Core 扩展边界」「Agent 配置合同」、ARCHITECTURE 的连续 owner、PM08 当前领域合同、PM09 C22-F02/F03、原 #2165「同次 Apply、旧 pair、限制与确认」、PM07 #2279/#2292 的原产品联系和 canonical 启动链。
