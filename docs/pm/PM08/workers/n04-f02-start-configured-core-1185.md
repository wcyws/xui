# N04-F02 — StartConfiguredCore：真实启动与服务绑定

关联 [Issue #1185](https://github.com/wcyws/xui/issues/1185)、[PM08 tracking #41](https://github.com/wcyws/xui/issues/41)。

## 当前事实与边界

2026-09-13，冻结实现基线 `dbf86a0153521779a337ad14f2f7e959e8ec54be`，含前置 #1188 / PR #1194 合并提交 `dfdac1a7092ad7753c5e8b229df9a089e27b5486`。N04-F02 实现提交为 `811e94532a4c912fdd734ca2db547fb94794fd81`，已通过 PM 独立验收，交付 [PR #1190](https://github.com/wcyws/xui/pull/1190)；最终 merge/Issue/分支与工作区回收事实记录于 tracking #41。

PM `01a098df-4146-7210-92b1-d3ea9f00f187`；Worker `01a098f7-81be-72d2-9e64-a641edde41d9`；assigned `/home/capi/.codex/worktrees/71a8/xui`；唯一任务分支 `codex/pm08-n04-f02-1185`。PM 独立确认本 Worker 为 Luna/max、danger-full-access/never、正式列表独立可见；本地 fresh 核验 capi 自身 HOME/CODEX_HOME/config/auth/token、sudo、Go 1.27.1、Git/GH 通过。Worker 已自然 completed/idle，PM 归档并核验 archived 列表，无 Active Worker；PM assigned `/home/capi/.codex/worktrees/ea70/xui`。共享 `/work/xui` 只读，旧 PM/Worker 链不恢复。

目标是启动调用方指定 binary 与唯一有效配置，复用 N04-F05 返回真实 RuntimeStatus。输入文件中的有效用户由上层按最新限制构造；本函数不生成资格、不执行 PM10 策略、不提交运行 revision。N07-F04/N08-F06、数据库确认 writer、下载/安装器及失败恢复均不在本任务实现范围。

允许代码仅 `internal/node/xray/` 中本函数及当前 runtime provider 的必要最小复用。Worker 实际文档只维护本文件；PM08 README/catalog 由 PM 维护，Supervisor 独占全局 STATUS/reminder/user/archive。

Supervisor 2026-09-13 另授予原 #1184 遗留回归的单文件例外：仅更新 `internal/node/state/trafficpolicy/repository_test.go` 中 `TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections` 的旧 CurrentVersion 断言（v5 → 当前 v6），保留 policy 功能断言，不改 PM10 业务或 migration。纳入本 #1185/#1190 唯一 Worker/分支/PR，不新增 Function。PM 已用 Go 1.27.1 单跑复现 `CurrentVersion = 6, want 5`；修复后 PM 以相同 `go test -count=1 ./internal/node/state/trafficpolicy -run '^TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections$'` 验证通过；PM10 tracking #715 接收交接。

Supervisor 2026-09-13 再明确授予本 #1185/#1190 的最小测试隔离例外：`internal/node/install/bootstrap_test.go` 与新增固定文件 `internal/node/install/bootstrap_contract_test.go`。原因是 install 内部测试的 `package install` → deploy → xray 测试编译边与生产 xray → install 依赖形成 import cycle。仅将原有只使用公开 Bootstrapper 接口、同时验证 BundleTargetValidator 的 ProductionStatePersists 测试移至 `package install_test`，内部 helper 保留全部 state/identity/rowCount/close 及 fail-forward 断言；等价真实 Bootstrapper → MetaRepository → BundleTargetValidator 链仍完整执行。未改 PM01 生产代码、迁移或模块结构。

## 实际读取的 Reference

| 来源 | 固定版本与文件 | 采用与拒绝 |
|---|---|---|
| XTLS/Xray-install | `e741a4f56d368afbb9e5be3361b40c4552d3710d`，`install-release.sh:482-634` | `install_xray` 安装 `/usr/local/bin/xray`；默认配置 `/usr/local/etc/xray/config.json`。`install_startup_service_file` 写 `xray.service` 和 drop-in，明确 `ExecStart=<binary> run -config <path>` 后 daemon-reload；start 是后续操作。采用单配置服务绑定与命令/状态分离；不照搬默认路径、空 `{}` 配置、下载器、多配置/实例 unit、sleep 或删除逻辑。 |
| XTLS/Xray-core | `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/main.go`、`main/run.go`、`common/platform/platform.go` | 明确 `run -config`；加载/创建失败 exit 23，`server.Start` 失败非零，之后等待信号。`getConfigFilePath` 在显式配置外仍可能追加 confdir 环境目录；`xray.location.confdir`/`XRAY_LOCATION_CONFDIR` 均有效。采用显式单文件和真实进程观察；拒绝把 test 成功、PID 或同名服务 active 当成输入配置生效。 |

install 源码位于本 PM assigned 的 gitignored `reference_projects/XTLS__Xray-install`；core 使用 `/work/xui/reference_projects/Xray-core` 只读 clean checkout，并核验 commit。未运行安装脚本，未修改共享 reference。

## 已闭合的 provider 与消费合同

PM01 前置 [#1188 / PR #1194](https://github.com/wcyws/xui/pull/1194) 补齐 `internal/node/install/xray_unit.go`，PM08 已读取合并代码并确认可消费。原有 bootstrap 仅渲染 Agent unit，通用 UnitInstaller 无 Xray 绑定；这项实际缺口已由 owning PM01 闭合，不再阻塞本任务。N07-F02 下载/安装仍非本片范围；输入 binary/config 已存在。

共享 catalog/reference_manifest 在 #1194 合并后交回 PM08，按当前已合并内容定向同步 N04-F02，不覆盖 PM01 provider 合同。当前 runtime provider 仍只返回 PID/RSS/start/exit；本实现复用它并额外核对本次进程绑定，不修改其只读快照语义。

PM01 与 PM08 已直接确认 provider 为 `UnitInstaller.BindXrayService(binary, configPath string) error`：真实 Install/daemon-reload，检查加载的 FragmentPath 正是写入文件且无 DropInPaths；已有 override 明确失败且保留文件。unit 使用 `/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- <binary> run -config <path>`，env 最终 exec binary。PM01 的 systemd 255 verify 已确认 dotted 名字不能用 UnsetEnvironment 清理，所以采用 env；PM08 已核对已合并的实际交付。provider 不启停，nil 不表示运行成功。

N04-F02 冻结最小签名为 `func (p *RuntimeStatusProvider) StartConfiguredCore(ctx context.Context, config ConfiguredCore) (RuntimeStatus, error)`，`ConfiguredCore` 仅含 `Binary` 与 `ConfigPath string`。生产构造器必须接 PM01 的真实 provider，无 no-op 默认。停止态前提承接 N07-F04 的 StopActive：启动前确认服务未运行（允许首次 unit 尚不存在），避免 start 的幂等行为把旧进程当本次加载；调用绑定 → start → N04-F05 → 核对实际主进程 binary/单配置 argv。额外 confdir、inactive、错误及不匹配不能 nil 成功，env wrapper 尚未 exec 到 binary 也不能成功。不暗加重启、停止、重试或恢复。

有效 binary/config 在本次启动观察期间由上层独占。结果只表示当次受管进程与输入绑定的真实快照，不承诺未来存活、Core API/业务 ready 或 revision 确认；完整 Apply、限额重施加和 revision 落库继续由上层闭合。观察失败保留已有观测结果与底层 cause，不回显配置内容或进程完整环境。

实际进程核对按 Linux `/proc/<pid>/cmdline` 的 NUL 分隔读取 argv，不能按空白拆分路径，也不能只做子串匹配；接受的 argv 精确对应 binary、run、-config、configPath，不接受额外配置或 test 参数。binary 核对使用真实 executable 文件身份，正常符号链接不能仅因 readlink 与输入文本不同被误拒绝。confdir 只判断两种变量是否仍有非空值，不输出完整 environ。错误测试与最小成功测试覆盖这些直接绑定语义，argv 使用期望 NUL 字节直接比较，不引入通用命令解析器。

停止态命令语义另经 systemd 官方 `v255` 的 `src/systemctl/systemctl-is-active.c` 核对：`is-active` 对 active/reloading 返回 0；未安装 unit 的 stdout 仍为 `inactive` 但 exit 4；已安装且 inactive 为 exit 3，failed 为 exit 3；activating/deactivating 虽可能 exit 3 也不能按停止态接受。必须同时识别输出状态。此为命令语义证据，不新增 systemd 实现范围。

当前开发宿主 PID 1 是 supervisord，不是 systemd；拥有 systemd 255 CLI。后续针对验证须区分真实生产 adapter/进程边界与真实 systemd 服务运行，不能用前者声称后者已完成。

## Worker 实现与调用证据

实现提交：`811e94532a4c912fdd734ca2db547fb94794fd81`。修改路径：`internal/node/xray/start_configured_core.go`、`internal/node/xray/start_configured_core_test.go`、`internal/node/xray/runtime_status.go` 仅增加真实安装器/文件身份 seam；另按授权例外修改 `internal/node/state/trafficpolicy/repository_test.go` 中指定迁移测试的 v5→v6 断言，以及 `internal/node/install/bootstrap_test.go`、`internal/node/install/bootstrap_contract_test.go` 的最小测试隔离，未改 PM01 生产代码、PM10 生产代码或 migration。

数据链为：`StartConfiguredCore(ctx, ConfiguredCore{Binary, ConfigPath})` → `systemctl is-active xray.service`（`inactive` exit 3/4 或 `failed` exit 3）→ `install.NewUnitInstaller().BindXrayService(Binary, ConfigPath)` → `systemctl start xray.service` → 直接调用 `p.GetRuntimeStatus(ctx)` → 用实际 MainPID 的 `/proc/<pid>/exe` 文件身份、精确 NUL argv 和两种 confdir 环境核对。构造器绑定真实 `install.UnitInstaller`；测试只替换包内私有 binder/runner/stat/readFile seam。

启动、观察或核对失败均不暗示服务已停止；尤其 start 成功后核对失败，返回已取得的 RuntimeStatus 与 cause，不自动 stop、rollback 或 retry。结果只代表当次快照，不承诺未来存活、API/业务 ready 或 revision 落库。

局限：若 `GetRuntimeStatus` 自身在 systemctl、解析或 `/proc/<pid>/status` 读取阶段失败，继续保留既有 provider 的零快照语义；StartConfiguredCore 只返回 provider 实际交付的 RuntimeStatus，不凭中间 PID 补造快照。

最小验证（Go 1.27.1）已通过：`go test -count=1 ./internal/node/xray ./internal/node/install`（含外部合同测试，已闭合上述 import cycle）；`go test -count=1 ./internal/node/state/trafficpolicy -run '^TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections$'`。已执行 gofmt。当前宿主 PID1 为 supervisord，未部署或声称真实 systemd/Xray 服务。

PM 独立验收于最终 Worker head `98a8f7bbc105aeb58e02de52f247bb83e04a9912` 完成：Go1.27.1 `go test -count=1 ./internal/node/xray ./internal/node/install` 与上述 trafficpolicy 指定单测均通过；gofmt/diff-check 通过。逐路径确认原有 identity/replay/fail-forward 断言与等价外部 consumer 证明保留，生产调用只新增本函数及 constructor 的真实 binder/stat seam。未执行真实 systemd/Xray 部署，不将 seam 测试夸大为端到端运行验收。
