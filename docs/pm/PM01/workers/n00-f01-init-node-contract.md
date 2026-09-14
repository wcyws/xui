# N00-F01 InitNode：身份与状态数据库

`install.NewBootstrapper().InitNode(cfg)` 返回 `result.Result[InitResult]`。配置中的 NodeID 必须非空且无首尾空白，原值持久化为 `node.id`；可选 StateDBPath 默认 `Layout.Path("var")/state.db`，Root 配置现有 Layout.Root。

顺序为 validate → detect → dirs → OpenStateDB → MigrateStateDB → MetaRepository Get/Set("node.id") → close → agent → units。同 ID 重放成功，不同已有 ID 不覆盖；打开的句柄只关闭一次，close failure 属于 state failure，后续失败保留已提交状态用于重试。N03-F05 是通用 provider，生产身份由 InitNode 写入。

`bootstrap` 与 `init` 共用 parser/config/printer；`--json` 成功只在 stdout 输出 InitResult，失败写 stderr 并退出非零。

目标尚未闭合：canonical Agent config writer 仍缺；当前 InitNodeConfig 不含 Core/API 输入，InitNode 不写 `/etc/xui/agent/config.json`。上游须传入与本次中心编译同源的显式地址，不能用已有严格 reader 或默认端口替代。

验证来源：代码修正 `750cf4d8c94bcb32dd589f6c14d7f7e3663b8a46`；真实 CLI 测试构建 xnode、以临时 Root 执行 init、重开 state.db、重放同 ID、拒绝不同 ID，并通过 BundleTargetValidator 消费持久身份。`go test -run '^TestBootstrapper_InitNode_' -count=100 ./internal/node/install`、CLI `TestRun_/TestRealCLI_`、race、vet 和当次全量测试通过。

交付来源：[PR #70](https://github.com/wcyws/xui/pull/70)。
