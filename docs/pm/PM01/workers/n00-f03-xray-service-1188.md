# N00-F03 — 指定 Xray binary/config 的服务绑定

任务 [#1188](https://github.com/wcyws/xui/issues/1188)，PM tracking [#21](https://github.com/wcyws/xui/issues/21)，consumer PM08 [#1185](https://github.com/wcyws/xui/issues/1185) / #41。

## 合同与边界

`func (u UnitInstaller) BindXrayService(binary, configPath string) error`。输入为已有绝对 Xray executable、已验证有效的唯一配置文件。上层负责停止态、配置独占和限制构造；本 provider 不检查/改变运行状态。

真实链：专用 Xray 模板 → 既有 UnitInstaller.Install → systemctl daemon-reload → systemctl show 加载属性核对。固定 `xray.service`，默认 `/etc/systemd/system/xray.service`。ExecStart 使用 `/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- <binary> run -config <config>`；env 最终 exec binary。路径按 systemd 参数规则转义空白、反斜线、引号、美元和百分号，拒绝无法表达的控制字符/非绝对路径，不扩展理论输入矩阵。

nil 仅表示真实写入、reload 成功且加载的 FragmentPath 是本次 unit、DropInPaths 为空；已有 drop-in 明确拒绝，保留不删除。绑定拒绝 DryRun（不能跳 reload 返回成功）。写入/reload/查询错误保留 cause。失败可能已写 unit 或 reload，不承诺事务回滚；不启停/enable 服务，不下载/拷贝 binary，不生成配置，不实现 PM10/Apply/运行状态。Agent 与 Install 既有语义保持。

## 路径与职责

Worker 仅改 `internal/node/install/templates.go`、`units.go`、对应测试，或同目录专用 `xray_unit.go`/`xray_unit_test.go` 小文件，以及本任务文件。不改 bootstrap、agent 业务、cmd/router/migration/runtime，也不删除失败恢复。PM 负责 PM01 README、既有 node-install-foundation.md 本次相关内容、catalog N00-F03/N04-F02 直接调用及 reference_manifest 定向集成。其他 owner 文档由 PM 精确交接。

唯一启动链遵守 docs/README.md → current requirements → dialogue index → archive index → 本 Worker 文件；再读 DELIVERY/GITHUB、本任务目标代码与 #1188 全文。无需展开历史任务。只在实际 assigned worktree 工作，不改共享 /work/xui。文档按相关性阶段整理，保留独有技术证据、删除失效执行指令，跨 owner 问题沿 Worker → PM01 → Supervisor。

## Reference 实读

- XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d`，`install-release.sh:526-620`：采用 binary run -config、service 基本字段、安装后 daemon-reload；不复制下载、模板实例、多配置、drop-in 删除或 start。只读 `/home/capi/.codex/worktrees/ea70/xui/reference_projects/XTLS__Xray-install`。
- XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go:getConfigFilePath`、`common/platform/platform.go:EnvFlag/GetConfDirPath`：显式 -config 仍叠加 confdir；dotted 名优先 uppercase。只读 `/work/xui/reference_projects/Xray-core`，必要时 git -c safe.directory 指定该目录。
- PM 实测 systemd 255：`UnsetEnvironment=xray.location.confdir` 被诊断为 invalid 并忽略；因此使用 env -u 两个名字，不误称单靠 uppercase 清理即可。

## 最小证明

Go 1.27.1：真实渲染 → 临时文件写入 → 注入 runner 断言 reload/show，固定 binary/config/env 清理；写入/reload/show 失败 cause 和 drop-in 拒绝；沿现有 Agent 测试证明无回归。以 systemd-analyze verify 检查真实生成 unit 语法，用 env 小探针证明两个变量均被清理。无需运行 systemd/Xray，不把这些测试称为真实服务启动。

## 执行记录

PM01 `01a098e2-68dd-78e2-adcd-7c539adbca80`；Worker session `01a098e4-c426-7211-9055-67f28797e4b0`，assigned `0404/xui`，capi 自身 HOME/CODEX_HOME/auth，`gpt-5.6-luna / max`、danger-full-access、approval never、sudo/GH `wcyws`/Go1.27.1 已 fresh 核验。初始 fresh main `4e809ed360899beaac5a424e5ac2a50dadeaff8f`；fresh fetch 后发现 `origin/main` 为 `97a47e5c75cf`，既有唯一分支 freeze `61123c3dfb9393d802b40879bba1fd47dbc7fa03`，已按授权 rebase，当前实现继续在 `codex/pm01-n00-f03-xray-service-1188`，未创建替代分支或触碰 `/work/xui`。

## Worker 实施证据

- 采用 Reference：XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的 `install-release.sh:526-620` 仅采纳基础 `xray.service` 字段与 `daemon-reload` 边界；拒绝其下载/复制 binary、实例模板、多配置 drop-in、drop-in 删除、capability/user 选择和启动行为，因为本任务输入、单配置、drop-in 保留和不启停合同更窄。
- 采用 Reference：XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:165-180`、`common/platform/platform.go:30-52,88-91` 证明 dotted confdir 优先且 uppercase 为备用名；因此最终 ExecStart 使用 `/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR --`。拒绝 `UnsetEnvironment=xray.location.confdir`，因为 PM 在 systemd 255 实测该 dotted 写法无效并被忽略。
- 实现仅新增 `internal/node/install/xray_unit.go`、`xray_unit_test.go`，并修正 `templates.go` 的 Agent/Xray 模板注释；冻结 API 为 `UnitInstaller.BindXrayService(binary, configPath string) error`。路径只接受绝对值和可表达字符，参数整体双引号包裹并按 systemd 规则处理反斜线、双引号、`$`、`%`；真实链复用既有 `Install` 写入/强制 reload，再用 `systemctl show` 核对本 unit `FragmentPath` 与空 `DropInPaths`。DryRun、drop-in、FragmentPath 不匹配和任一失败均拒绝并保留已写内容/底层 cause；不启停、enable、状态写、删除恢复或生成配置。
- 最小证明已通过：`/home/capi/.local/go1.27.1/bin/go test ./internal/node/install -count=1`；其中真实临时特殊路径 unit（空格、单双引号、反斜线、`$`、`%`）执行 `systemd-analyze verify` 且 stderr 无诊断，env probe 确认两个 confdir 名称均在最终 exec 前清除；写入/reload/show cause、drop-in 保留、FragmentPath 核对、DryRun 拒绝和既有 Agent 测试均覆盖。无未完成债授权。
- 收口全仓 `/home/capi/.local/go1.27.1/bin/go test ./...`：本任务相关包及其余包通过；唯一失败为未修改的 `internal/node/state/trafficpolicy/TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections`（实际 CurrentVersion 6、旧断言 5），不属本任务允许路径，未处理。
