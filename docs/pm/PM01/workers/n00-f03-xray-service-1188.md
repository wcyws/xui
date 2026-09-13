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

PM01 `01a098e2-68dd-78e2-adcd-7c539adbca80`，assigned `327c/xui`，capi 自身 HOME/CODEX_HOME/auth，Astra medium、danger-full-access、approval never、sudo/GH wcyws/Go1.27.1 已核验。初始 fresh main `4e809ed360899beaac5a424e5ac2a50dadeaff8f`。唯一分支 `codex/pm01-n00-f03-xray-service-1188`。Worker 启动待实际核验，不预记 Active。无未完成债授权。
