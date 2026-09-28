# N08-F06 当前已应用 Bundle 原始配置来源子片

Issue [#1594](https://github.com/wcyws/xui/issues/1594)，PM08 tracking [#41](https://github.com/wcyws/xui/issues/41)，限制主线 [#1403](https://github.com/wcyws/xui/issues/1403)。本片只交给后继 PM10 N06-F05 一个可重开的、按当前已记录运行 revision 配对的原始 CoreConfig 来源；完整 N08-F06 ApplyBundle、F05、Agent 装配、资格同步与业务 ready 仍未接线。唯一产品分支 `codex/pm08-n08-f06-source-1594`，基线 `bb442ea5e0a37a104d8628588cacf937956ed699`；正式 Worker `WORKER-PM08-1594` 由 PM08-1594 独占管理，使用项目 `.worktrees/pm08-n08-f06-worker-1594` 的干净 detached 树，启动、文档取版和产品终验见 [PM08 README](../README.md) 与 [tracking #41](https://github.com/wcyws/xui/issues/41)。

## 真实边与最小结果

中心 `BuildMatchedPolicyBundle` 从同一持久 revision 的编译产物生成 Bundle v2，`bundle.Bundle.CoreConfig()` 保有完整未过滤 JSON；节点 `InspectBundle` 读 manifest，`ExtractBundle` 只产生本次 staging 文件。生产 `RunningConfigRepo.Get/Upsert` 的 `RunningConfigState` 保存调用方观察的 `RunningRevisionID/CoreType/CoreVersion/BinaryPath/ConfigPath`，本身不探测 Core。PM10 F08 从同次完整 JSON 过滤 Hysteria `settings.clients`，N04-F09 随后替换唯一有效文件，故有效文件不能作为被移除用户的认证来源。Plan 与七字段 policy 没有 `auth` 或 VLESS UUID/Flow。

在 `internal/node/deploy/current_bundle_source.go` 冻结以下可调用 API；名称和参数是本片合同：

```go
type CurrentBundleConfig struct {
    RevisionID     string
    CoreType       string
    CoreVersion    string
    Core           xray.ConfiguredCore
    CompleteConfig json.RawMessage
}

func RetainAppliedBundle(receivedPath, stateDBPath string, observed stateslots.RunningConfigState, actualCore xray.ConfiguredCore) error
func ReadCurrentBundle(stateDBPath string, running *stateslots.RunningConfigRepo, actualCore xray.ConfiguredCore) (CurrentBundleConfig, error)
```

`RetainAppliedBundle` 在上层已完成真实运行及限制确认、尚未最终记录成功的窗口，由 caller 交其最终 `observed`；本函数只校验该观察与 Bundle/绑定一致，不主动确认 Core、不调用 `Upsert`。只接受 `RuntimeStateApplied/StatusSucceeded`、`RequestedRevisionID == RunningRevisionID != ""`、空 `SourceRevisionID`、完整 Xray Core metadata，并逐字匹配 manifest 的 v2/revision/CoreType/CoreVersion 与 caller 给的 `actualCore.Binary/ConfigPath`。直接复制收到的同一 Bundle wire 字节，不从过滤后的有效文件、Plan 或 policy 重建。原收到文件仍由外围管理；本片不清 inbox。

持久位置由既有 Agent `state_db_path` 唯一确定，无新配置项或 DB 列：目录为 `stateDBPath + ".bundles"`，文件为该目录下 `hex.EncodeToString([]byte(RunningRevisionID)) + ".json"`。编码只用于安全文件名，返回和比较的 persistent ID 保持原样。目录/文件分别用私有权限 `0700`/`0600`，同目录临时文件写完后原子改名；任何校验、读取或写入失败不能留下可读的部分目标或改动已有源。同一 revision 的重复调用仅在原 wire 字节完全相同时成功，冲突字节报错。每个已保留 revision 的原始 Bundle 是不可变接收工件；**只有 production running state 选择当前版本**。旧版文件在本片不删除，防止新版本记录失败时丢掉旧源；后继 N08-F08 清理必须保护当前已记录 revision 的源，且不得把旧文件当备用配置自动回退。

`ReadCurrentBundle` 每次经传入的生产 `RunningConfigRepo.Get()` 取当前记录，在进程/Agent 重开后用同一个 `stateDBPath` 推导上述路径；没有记录、迁移遗留的未核实 `SourceRevisionID`、unknown/unavailable 或空 `RunningRevisionID` 均失败。applied/succeeded 或保留先前已确认 `RunningRevisionID` 的 unchanged/restored/failed 可读；按 **RunningRevisionID** 而非新请求 ID 选文件。读取原 wire 经公共 `bundle.Bundle` JSON 解码，要求 v2、匹配的原样 revision/CoreType/CoreVersion 与非空 CoreConfig JSON 对象，再对比记录里的 binary/config path 和 caller 的 `actualCore`，返回原始 `json.RawMessage`、revision 和该实际绑定。没有源、错版、损坏均返回零结果和错误；不从当前有效文件、旧 revision、中心或其他目录回退。Core API endpoint 仍由后继 caller 从实际 Agent 配置取得，本来源不伪造它；路径比较和持久 state 读取也不等于当前 Core 正在运行。

错误最小合同：缺文件保留 `os.ErrNotExist`；revision/Core/实际路径不符用可 `errors.Is` 的 `ErrCurrentBundleSourceMismatch`；wire 解码失败、缺 CoreConfig 或 CoreConfig 非 JSON 对象用 `ErrCurrentBundleSourceInvalid` 并保留底层可用 cause；非 Xray 复用既有 `ErrBundleCoreUnsupported`。其他文件/DB 错误用 `%w` 保留 cause。错误只写阶段、路径、revision 等非认证信息，不输出原配置或 auth；失败不返回可用配置，不写有效配置、policy、counter、running state、执行报告或 ready。

上层日后须在同一应用窗口协调：本次 Bundle 的检查和 Core/限制真实成功后，以 caller 的最终观察保留收到的 Bundle，随后由原 N08-F07/RunningConfigRepo 记录；重开后读取此来源并另行确认实际 Core 与重施加所有当前限制。文件源的存在、记录或正 PID 都不能单独推进 applied/ready。F07 `AlterInbound(AddUser)` 只能操作现存 handler；被移除的整个 handler 由后继受控重建恢复，F05 重建后全量限制成功才 ready，不递归调用自身重启。

## Worker 允许范围与最小证明

- 生产只改 `internal/node/deploy/current_bundle_source.go`；测试只用同目录 `current_bundle_source_test.go`、`current_bundle_source_integration_test.go`；文档只更新本文件的实现/验证/Reference 证据。PM 独占 `docs/pm/PM08/README.md`、#41、唯一产品 PR、下游交接与终验。确需其他生产路径、共享 Bundle 类型或业务代码删除，先沿 Worker→PM08-1594→SUPERVISOR 报告作用/原因/影响，不越界实施。
- 一个真实场景证明 `BuildMatchedPolicyBundle`/Bundle wire→`InspectBundle`/`ExtractBundle`→生产 Node `OpenStateDB/MigrateStateDB/RunningConfigRepo`→保留→关闭重开后读取同一 revision 的完整原始 JSON 和绑定。真实 PM10 F08→PM08 N04-F09 过滤有效 Hysteria 文件后，读取仍含被移除用户的原始 `auth/email/level`，可作为一次真实恢复输入；可复用固定官方 Xray `26.7.28/5ca6f4b` 及现有受控 systemctl harness，不把此证明称为完整 F05/Agent ready。
- 定向证明错版、缺源、损坏均零结果/错误，旧已确认 revision 的保留源不被新版本失败破坏。只跑该功能必要的 Go 测试/编译、`gofmt` 与 diff-check；不做错误穷举、覆盖率或重复全仓测试。不得用 mock/noop 成功代替真实 Bundle、running repo 或 Core 行为。

## 本次实际 Reference

- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：已读 `app/proxyman/command/command.go` 约 73–110 行，`AddInbound/RemoveInbound` 与 `AlterInbound` 分开且后者必须取得现存 handler；`infra/conf/hysteria.go` 的 `HysteriaUserConfig{Auth,Level,Email}` 与 `Clients` 实际进入认证集合。采用完整原始用户对象及被移除 handler 需重建的边界；不增造 AddInbound provider。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：已读 `internal/web/service/xray.go` 的 `GetXrayConfig`（约 144–330）从持久模板、入站和客户记录重新构造完整配置，含 Hysteria auth；`RestartXray`（约 1350–1400）再选择热应用或重启。采用“原始完整来源独立于当前过滤结果”；不复制其面板 DB、商业资格、热应用兜底或重启编排。
- `1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923`：已读 `agent/app/service/nginx_utils.go` 约 241–258 行，检查/reload 失败时写回旧文件内容，不确认旧进程已重载。采用文件与真实进程结果分离；不复制其文件回滚或把文件可读当运行成功。三份 Reference 均只读，没有复制源码。

启动与通信：先按实际 cwd 的 `docs/README.md` 唯一链和本任务文件读 current；Role 职责、模型、权限见 `docs/core/DELIVERY.md`，正式通信/回执见 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑`，Git 文档取版见 `docs/core/GITHUB.md#相关文档的及时同步`。本人消息箱 `WORKER-PM08-1594`，直接上级 `PM08-1594`，共享入口 `/work/xui/tools/role-mailbox/role-mailbox`、运行区 `/work/xui/.local/role-mailbox`。Worker 不管理 Zcode；判断冲突先暂停冲突部分并报告 PM。

## Worker 实现与验证（2026-09-28）

- `internal/node/deploy/current_bundle_source.go` 已实现冻结的 `RetainAppliedBundle` 与 `ReadCurrentBundle`。前者只核 caller 已确认的 applied/succeeded 观察、同版 v2 Bundle 和实际 Xray 路径，将收到的原 wire 写为按原样 revision 编码命名的私有不可变文件；同版仅原字节完全相同可重复，使用同目录临时文件及不覆盖目标的原子 rename。后者每次读生产 `RunningConfigRepo.Get()`，只由记录的 `RunningRevisionID` 选源，并核同版 manifest、对象型完整 CoreConfig 和 caller 实际绑定；失败返回零结果，不读取有效过滤文件或旧源回退。两函数均不探测 Core、不写 running state/policy/ready。
- `current_bundle_source_test.go` 用真实 Node `OpenStateDB/MigrateStateDB/RunningConfigRepo` 验证保存前不可读、保存后重开选择、`restored/failed` 仍选旧 running revision、同字节幂等/冲突不覆写、私有权限、错版/损坏/缺源的零结果与分类，及新版本保留失败不破坏旧源。
- `current_bundle_source_integration_test.go` 用生产 Controller migration 与 typed `CreateRevision` 保存同版完整 Hysteria JSON 工件，实际 `BuildMatchedPolicyBundle`/Bundle wire→`InspectBundle`/`ExtractBundle`→Node migration/七字段 policy 存取与 `EvaluateAllPolicies`→真实 PM10 F08、PM08 N04-F09。固定官方 Xray `26.7.28/5ca6f4b` 检查并运行过滤后的文件，受控 `systemctl` 仅隔离主机服务命令；F09 返回正 PID。有效文件不含被禁用用户，按最终 caller 观察保留原 Bundle 并 `Upsert`，关闭重开 Node DB 后读取的同版来源仍含其原始 `auth/email/level`。此测试不声称完整 Apply/F05 或业务 ready。
- Worker 再核 Reference：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go` 与 `infra/conf/hysteria.go` 确认现存 handler 限制和 `Auth/Level/Email`；`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go` 确认完整原始配置由持久输入构建后另行应用；`1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx_utils.go` 确认配置文件回写与 reload 结果应分开。采用独立于过滤有效文件的原 Bundle 来源，不复制面板数据库、热应用/回滚编排或 Core handler 操作。
- 验证命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestCurrentBundleSource' -count=1 -v`，3 个顶层测试 PASS、0 FAIL、0 SKIP；`gofmt` 与提交前 `git diff --check` 通过。官方 Xray 版本输出为 `26.7.28/5ca6f4b`。
