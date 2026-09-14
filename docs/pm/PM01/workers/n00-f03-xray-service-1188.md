# N00-F03 — 指定 Xray binary/config 的服务绑定

任务 [#1188](https://github.com/wcyws/xui/issues/1188)，PM tracking [#21](https://github.com/wcyws/xui/issues/21)，consumer PM08 [#1185](https://github.com/wcyws/xui/issues/1185) / #41。

## 合同与边界

`func (u UnitInstaller) BindXrayService(binary, configPath string) error`。输入为已有绝对 Xray executable、已验证有效的唯一配置文件。上层负责停止态、配置独占和限制构造；本 provider 不检查/改变运行状态。

真实链：专用 Xray 模板 → 既有 UnitInstaller.Install → systemctl daemon-reload → systemctl show 加载属性核对。固定 `xray.service`，默认 `/etc/systemd/system/xray.service`。ExecStart 使用 `/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- <binary> run -config <config>`；env 最终 exec binary。路径按 systemd 参数规则转义空白、反斜线、引号、美元和百分号，拒绝无法表达的控制字符/非绝对路径，不扩展理论输入矩阵。

nil 仅表示真实写入、reload 成功且加载的 FragmentPath 是本次 unit、DropInPaths 为空；已有 drop-in 明确拒绝，保留不删除。绑定拒绝 DryRun（不能跳 reload 返回成功）。写入/reload/查询错误保留 cause。失败可能已写 unit 或 reload，不承诺事务回滚；不启停/enable 服务，不下载/拷贝 binary，不生成配置，不实现 PM10/Apply/运行状态。Agent 与 Install 既有语义保持。

## 实际修改范围

产品代码新增 `internal/node/install/xray_unit.go`、`xray_unit_test.go`，`templates.go` 只改注释。PM 同步 PM01 README、既有 node-install-foundation 技术合同、N00-F03/N04-F02 直接调用目录和本次 reference_manifest。未修改 bootstrap、Agent 业务、cmd/router/migration/runtime；失败恢复保持。

## Reference 实读

- XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d`，`install-release.sh:526-620`：采用 binary run -config、service 基本字段、安装后 daemon-reload；不复制下载、模板实例、多配置、drop-in 删除或 start。当次只读来源 `/home/capi/.codex/worktrees/ea70/xui/reference_projects/XTLS__Xray-install`。
- XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go:getConfigFilePath`、`common/platform/platform.go:EnvFlag/GetConfDirPath`：显式 -config 仍叠加 confdir；dotted 名优先 uppercase。当次只读来源 `/work/xui/reference_projects/Xray-core`。
- PM 实测 systemd 255：`UnsetEnvironment=xray.location.confdir` 被诊断为 invalid 并忽略；因此使用 env -u 两个名字，不误称单靠 uppercase 清理即可。

## 验收与交付证据

- [PR #1194](https://github.com/wcyws/xui/pull/1194)；Worker 产品提交 `2bfeaf345f279f55439c0e138dd647ebe45b6818`，基线 `97a47e5c75cfc0b24dc6e40405e7bdbc35cac197`。PM 独立逐行检查实现、允许路径、调用链和数据流；未改已有 Agent 模板或 Install 业务。
- PM 在自己的 `327c/xui` 用 `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/node/install ./cmd/xnode` 通过。真实模板→临时文件→单次 reload→show 顺序、DropInPaths 保留并拒绝、FragmentPath 错配、DryRun 拒绝、reload/show cause 与既有 Install write cause/Agent 路径均覆盖；gofmt、diff-check 通过。
- 包内特殊路径（空格、单双引号、反斜线、美元、百分号）真实生成 unit，通过 systemd 255 `systemd-analyze verify` 且无诊断。环境探针直接 `env -u ... -- /usr/bin/env`，不用 shell，证明两个 confdir 名称均被清理。PM 独立 Python 无 shell 探针也通过。`Type=simple` 不承诺 exec/ready；没有启动 systemd/Xray，不声称真实服务运行。
- systemd v255 固定提交 `db11bab38ccf1ed257f310d29070843d4c58ea01`，`src/systemctl/systemctl.c:595-617`：显式 --property 会显示空值，因此要求 FragmentPath/DropInPaths 两键存在，不加空输出兜底。采用该属性语义，未复制 systemd 内部管理实现。
- Worker 额外全仓验证发现既有 `internal/node/state/trafficpolicy/repository_test.go:243` 的 `TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections` 仍期待版本5而实际6。PM在未包含本片产品代码的 `97a47e5c` 单独复现，该旧断言已由 PM08 [PR #1190](https://github.com/wcyws/xui/pull/1190) 修正，并保留其独立验证证据。本 PR 不改该 owner 路径，不把全仓称为通过。无本片未完成债。

最终 provider merge 与任务回收证据见 [tracking #21](https://github.com/wcyws/xui/issues/21)。

## PM08 消费交接

Provider 为具体 `install.UnitInstaller`，`install.NewUnitInstaller().BindXrayService(binary, configPath)`；固定 unit 默认位置 `/etc/systemd/system/xray.service`。PM08 已确认先满足停止态再绑定，绑定成功后 start 并经 N04-F05/实际进程核对返回快照；其 [PR #1190](https://github.com/wcyws/xui/pull/1190) 已合并为 `399c001d1cacc83930c39baa39ba37945d7bad5f`；`internal/node/xray/runtime_status.go` 的生产 constructor 注入 `install.NewUnitInstaller()`，`start_configured_core.go:26` 实际调用绑定，随后 start、读取状态并核对进程。nil 不能作为启动、业务 ready、PM10 限制或运行 revision 的证明。完整 Apply、资格/限制、生产 Agent composition 均不在本片。
