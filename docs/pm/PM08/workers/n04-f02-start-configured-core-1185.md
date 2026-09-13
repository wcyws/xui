# N04-F02 — StartConfiguredCore：真实启动与服务绑定

关联 [Issue #1185](https://github.com/wcyws/xui/issues/1185)、[PM08 tracking #41](https://github.com/wcyws/xui/issues/41)。

## 当前事实与边界

2026-09-13，基线 `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`。N04-F02 尚未实现；Supervisor 已接受 service binding 前置并派 PM01 定向补齐。原任务等待冻结接口与 provider 合并后继续，不终止或重建角色链。没有创建 Worker，没有产品实现或运行成功声明。

PM `01a098df-4146-7210-92b1-d3ea9f00f187`，assigned `/home/capi/.codex/worktrees/ea70/xui`；唯一任务分支 `codex/pm08-n04-f02-1185`。fresh 核验 capi 自身 HOME/CODEX_HOME/config/auth/token、Astra medium、danger-full-access/never、sudo、Go 1.27.1 均通过。共享 `/work/xui` 只读，旧 PM/Worker 链不恢复。

目标是启动调用方指定 binary 与唯一有效配置，复用 N04-F05 返回真实 RuntimeStatus。输入文件中的有效用户由上层按最新限制构造；本函数不生成资格、不执行 PM10 策略、不提交运行 revision。N07-F04/N08-F06、数据库确认 writer、下载/安装器及失败恢复均不在本任务实现范围。

允许代码仅 `internal/node/xray/` 中本函数及当前 runtime provider 的必要最小复用。允许文档仅本文件、PM08 README，以及 #1185 指定 catalog 的 N04-F02/必要直接 provider 和实际 reference 记录。Supervisor 独占全局 STATUS/reminder/user/archive。

Supervisor 2026-09-13 另授予原 #1184 遗留回归的单文件例外：仅更新 `internal/node/state/trafficpolicy/repository_test.go` 中 `TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections` 的旧 CurrentVersion 断言（v5 → 当前 v6），保留 policy 功能断言，不改 PM10 业务或 migration。纳入本 #1185/#1190 唯一 Worker/分支/PR，不新增 Function。PM 已用 Go 1.27.1 单跑复现 `CurrentVersion = 6, want 5`；修复后以相同 `go test -count=1 ./internal/node/state/trafficpolicy -run '^TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections$'` 验证，并向 PM10 tracking #715 交接。

## 实际读取的 Reference

| 来源 | 固定版本与文件 | 采用与拒绝 |
|---|---|---|
| XTLS/Xray-install | `e741a4f56d368afbb9e5be3361b40c4552d3710d`，`install-release.sh:482-620`、`:622-634` | `install_xray` 安装 `/usr/local/bin/xray`；默认配置 `/usr/local/etc/xray/config.json`。`install_startup_service_file` 写 `xray.service` 和 drop-in，明确 `ExecStart=<binary> run -config <path>` 后 daemon-reload；start 是后续操作。采用单配置服务绑定与命令/状态分离；不照搬默认路径、空 `{}` 配置、下载器、多配置/实例 unit、sleep 或删除逻辑。 |
| XTLS/Xray-core | `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/main.go`、`main/run.go`、`common/platform/platform.go` | 明确 `run -config`；加载/创建失败 exit 23，`server.Start` 失败非零，之后等待信号。`getConfigFilePath` 在显式配置外仍可能追加 confdir 环境目录；`xray.location.confdir`/`XRAY_LOCATION_CONFDIR` 均有效。采用显式单文件和真实进程观察；拒绝把 test 成功、PID 或同名服务 active 当成输入配置生效。 |

install 源码位于本 PM assigned 的 gitignored `reference_projects/XTLS__Xray-install`；core 使用 `/work/xui/reference_projects/Xray-core` 只读 clean checkout，并核验 commit。未运行安装脚本，未修改共享 reference。

## 已核实的前置缺口

- `internal/node/xray/runtime_status.go` 固定查询 `xray.service` 的 PID/start/exit 与 `/proc/<pid>/status`；`RuntimeStatus` 不含 binary、配置或 revision 身份。StopActive/RestartActive 也只操作同名服务。
- `internal/node/install/bootstrap.go:195` 只调用 `RenderAgentUnit`；`templates.go` 只有 agent unit。N00-F03 `UnitInstaller.Install` 能写传入模板并 daemon-reload，但没有 Xray 模板或 binary/config 到有效 unit 的生产绑定调用。
- current N00-F03 合同由 PM01 拥有，职责包含 agent/xray/cert units；代码注释仍说 Xray unit 属于别的 PM。这处精确 ownership/实现缺口需 Supervisor 协调 PM01，不能由本片静默扩张。
- N07-F02 InstallCore 尚未实现；本片只消费已经存在的 binary/config，不以新增下载器补齐。现有 Bundle 候选检查与单运行状态存储不安装 unit。

## 最小依赖任务与恢复条件

前置 [#1188](https://github.com/wcyws/xui/issues/1188)，PM01 `01a098e2-68dd-78e2-adcd-7c539adbca80` 正式负责。PM01 独占当前共享 catalog/reference_manifest 写入；PM08 等前置合并后再修改。需要 N00-F03 的 Xray service binding：在 `internal/node/install/` 的模板与既有 unit writer 内，接受明确且已存在的 binary/config 路径，生成固定 `xray.service` 的单文件启动绑定并 daemon-reload。约定实际 argv、服务身份/所需文件访问、配置目录环境处理；不得让旧 drop-in 改写实际 ExecStart。只做服务绑定，不下载、不生成有效用户、不启停、不确认 revision、不改 agent 配置 schema。

验收应证明实际 unit/有效 ExecStart 使用输入 binary/config，错误保留 cause，既有 agent unit 与有效配置不变。所需路径为 `internal/node/install/templates.go`、`units.go` 及其针对测试，是否需最小新文件由 owning PM 落定。此为依赖建议，不宣称已获跨 owner 修改授权或已存在接口。

PM01 与 PM08 已直接确认 provider 为 `UnitInstaller.BindXrayService(binary, configPath string) error`：真实 Install/daemon-reload，检查加载的 FragmentPath 正是写入文件且无 DropInPaths；已有 override 明确失败且保留文件。unit 使用 `/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- <binary> run -config <path>`，env 最终 exec binary。PM01 的 systemd 255 verify 已确认 dotted 名字不能用 UnsetEnvironment 清理，所以采用 env；PM08 验收时再次核对实际交付。provider 不启停，nil 不表示运行成功。

N04-F02 拟定最小签名为 `func (p *RuntimeStatusProvider) StartConfiguredCore(ctx context.Context, config ConfiguredCore) (RuntimeStatus, error)`，`ConfiguredCore` 仅含 `Binary` 与 `ConfigPath string`。生产构造器必须接 PM01 的真实 provider，无 no-op 默认。停止态前提承接 N07-F04 的 StopActive：启动前确认服务未运行（允许首次 unit 尚不存在），避免 start 的幂等行为把旧进程当本次加载；调用绑定 → start → N04-F05 → 核对实际主进程 binary/单配置 argv。额外 confdir、inactive、错误及不匹配不能 nil 成功，env wrapper 尚未 exec 到 binary 也不能成功。不暗加重启、停止、重试或恢复。

有效 binary/config 在本次启动观察期间由上层独占。结果只表示当次受管进程与输入绑定的真实快照，不承诺未来存活、Core API/业务 ready 或 revision 确认；完整 Apply、限额重施加和 revision 落库继续由上层闭合。观察失败保留已有观测结果与底层 cause，不回显配置内容或进程完整环境。

实际进程核对按 Linux `/proc/<pid>/cmdline` 的 NUL 分隔读取 argv，不能按空白拆分路径，也不能只做子串匹配；接受的 argv 精确对应 binary、run、-config、configPath，不接受额外配置或 test 参数。binary 核对使用真实 executable 文件身份，正常符号链接不能仅因 readlink 与输入文本不同被误拒绝。confdir 只判断两种变量是否仍有非空值，不输出完整 environ。错误测试与最小成功测试应覆盖这些直接绑定语义，无需扩成通用命令解析器。

停止态命令语义另经 systemd 官方 `v255` 的 `src/systemctl/systemctl-is-active.c` 核对：`is-active` 对 active/reloading 返回 0、not-found 返回 4、其他非 active 返回 3；必须同时识别输出状态，不能把 activating/deactivating 的 exit 3 当已停止。此为命令语义证据，不新增 systemd 实现范围。

当前开发宿主 PID 1 是 supervisord，不是 systemd；拥有 systemd 255 CLI。基线 Go 1.27.1 `go test -count=1 ./internal/node/xray` 通过。后续针对验证须区分真实生产 adapter/进程边界与真实 systemd 服务运行，不能用前者声称后者已完成。

Worker 创建时必须使用独立可见可恢复正式任务、Luna max、当前用户自身环境、完全访问/never，先实测启动再记 Active。唯一启动链为 docs/README.md → 当前用户要求 → 对话索引 → archive 索引 → 本任务；历史默认不展开。Worker 只修改授权实现/测试和本文件，PM 维护 README/catalog；冲突沿 Worker → PM → Supervisor。最小验证只覆盖 binary/config/service 绑定、真实 provider 调用、启动/观察失败 cause 与 inactive/不匹配，不做全仓测试或通用框架。
